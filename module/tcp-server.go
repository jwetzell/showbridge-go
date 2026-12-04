package module

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/jwetzell/showbridge-go/routing"
)

func init() {
	RegisterModule(ModuleRegistration{
		Type:        "net.tcp.server",
		Title:       "TCP Server",
		Description: "Listens for incoming TCP connections on the specified IP and port",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"ip": {
					Title:       "IP",
					Description: "the IP address to bind the TCP server to",
					Type:        "string",
					Default:     json.RawMessage(`"0.0.0.0"`),
				},
				"port": {
					Title:       "Port",
					Description: "the port for the TCP server to listen on",
					Type:        "integer",
					Minimum:     jsonschema.Ptr[float64](1024),
					Maximum:     jsonschema.Ptr[float64](65535),
				},
				"framer": {
					Ref: "https://showbridge.io/framer.schema.json",
				},
			},
			Required:             []string{"port", "framer"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(moduleConfig config.ModuleConfig) (routing.Module, error) {
			moduleParams := moduleConfig.Params
			portNum, err := moduleParams.GetInt("port")
			if err != nil {
				return nil, fmt.Errorf("net.tcp.server port error: %w", err)
			}

			framerConfigRaw, ok := moduleParams["framer"]
			if !ok {
				return nil, fmt.Errorf("net.tcp.server framer config not found")
			}

			framerConfig, err := framer.AnyToFramerConfig(framerConfigRaw)
			if err != nil {
				return nil, fmt.Errorf("net.tcp.server framer config invalid: %w", err)
			}

			framerRegistration, ok := framer.GetFramerRegistration(framerConfig.Type)
			if !ok {
				return nil, fmt.Errorf("net.tcp.server unknown framer type: %s", framerConfig.Type)
			}

			inFramer, err := framerRegistration.New(framerConfig)

			if err != nil {
				return nil, fmt.Errorf("net.tcp.server error creating inFramer: %w", err)
			}

			ipString, err := moduleParams.GetString("ip")
			if err != nil {
				if errors.Is(err, config.ErrParamNotFound) {
					ipString = "0.0.0.0"
				} else {
					return nil, fmt.Errorf("net.tcp.server ip error: %w", err)
				}
			}

			addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", ipString, uint16(portNum)))
			if err != nil {
				return nil, err
			}
			return &TCPServer{inFramer: inFramer, framerRegistration: framerRegistration, framerConfig: framerConfig, Addr: addr, config: moduleConfig, logger: CreateLogger(moduleConfig)}, nil
		},
	})
}

type tcpConnection struct {
	conn         *net.TCPConn
	framedWriter *framer.FramedWriter
}

type TCPServer struct {
	config                config.ModuleConfig
	Addr                  *net.TCPAddr
	inFramer              framer.Framer
	framerConfig          config.FramerConfig
	framerRegistration    framer.FramerRegistration
	ctx                   context.Context
	router                routing.Router
	wg                    sync.WaitGroup
	connections           []tcpConnection
	connectionsMu         sync.RWMutex
	logger                *slog.Logger
	cancel                context.CancelFunc
	listener              *net.TCPListener
	mu                    sync.Mutex
	connectionShutdownCtx context.Context
	connectionShutdown    context.CancelFunc
}

func (ts *TCPServer) handleClient(client *net.TCPConn) {
	ts.connectionsMu.Lock()

	framerInstance, err := ts.framerRegistration.New(ts.framerConfig)
	if err != nil {
		ts.logger.Error("error creating framer for connection", "remoteAddr", client.RemoteAddr().String(), "framerConfig", ts.framerConfig)
		return
	}
	tc := tcpConnection{conn: client, framedWriter: framer.NewFramedWriter(client, framerInstance)}
	ts.connections = append(ts.connections, tc)
	ts.connectionsMu.Unlock()
	ts.logger.Debug("connection accepted", "remoteAddr", client.RemoteAddr().String())
	defer func() {
		err := client.Close()
		if err != nil {
			ts.logger.Error("tcp server client close error", "error", err)
		}
		ts.connectionsMu.Lock()
		for i := 0; i < len(ts.connections); i++ {
			if ts.connections[i].conn == client {
				ts.connections = slices.Delete(ts.connections, i, i+1)
				break
			}
		}
		ts.connectionsMu.Unlock()
		ts.logger.Debug("connection closed", "remoteAddr", client.RemoteAddr().String())
	}()

	buffer := make([]byte, 1024)
	for ts.ctx.Err() == nil && ts.connectionShutdownCtx.Err() == nil {
		err := client.SetDeadline(time.Now().Add(time.Millisecond * 200))
		if err != nil {
			ts.logger.Error("tcp server set deadline error", "error", err)
			continue
		}
		byteCount, err := client.Read(buffer)
		if err != nil {
			opErr, ok := err.(*net.OpError)
			if ok {
				// NOTE(jwetzell) we hit deadline
				if opErr.Timeout() {
					continue
				}
			}
			break
		}
		if ts.inFramer != nil {
			if byteCount > 0 {
				messages := ts.inFramer.Decode(buffer[0:byteCount])
				for _, message := range messages {
					if ts.router != nil {
						contextWriter := routing.NewContextWriter(tc.framedWriter)
						contextWithWriter := context.WithValue(ts.ctx, routing.WriterContextKey, contextWriter)
						ts.router.HandleInput(contextWithWriter, ts.config.Id, message)
					} else {
						ts.logger.Error("input received but no input handler is configured")
					}
				}
			}
		}
	}
}

func (ts *TCPServer) Start(ctx context.Context, router routing.Router) error {
	ts.logger.Debug("running")
	ts.mu.Lock()
	ts.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	ts.ctx = moduleContext
	ts.cancel = cancel

	shutdownCtx, shutdownCancel := context.WithCancel(context.Background())
	ts.connectionShutdownCtx = shutdownCtx
	ts.connectionShutdown = shutdownCancel

	listener, err := net.ListenTCP("tcp", ts.Addr)
	if err != nil {
		ts.mu.Unlock()
		return err
	}
	ts.listener = listener
	ts.mu.Unlock()
	ts.wg.Add(1)

AcceptLoop:
	for ts.ctx.Err() == nil {
		conn, err := listener.AcceptTCP()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break AcceptLoop
			}
			select {
			case <-ts.ctx.Done():
				break AcceptLoop
			default:
				ts.logger.Debug("problem with listener", "error", err)
			}
		} else {
			ts.wg.Go(func() {
				ts.handleClient(conn)
			})
		}
	}
	ts.wg.Done()
	<-ts.ctx.Done()
	ts.logger.Debug("done")
	return nil
}

func (ts *TCPServer) Write(ctx context.Context, data []byte) error {
	if data == nil {
		return errors.New("data cannot be nil")
	}
	ts.connectionsMu.Lock()
	defer ts.connectionsMu.Unlock()
	var errorString strings.Builder

	for _, connection := range ts.connections {
		_, err := connection.framedWriter.Write(data)
		if err != nil {
			fmt.Fprintf(&errorString, "%s\n", err.Error())
		}
	}

	if errorString.String() == "" {
		return nil
	}
	return fmt.Errorf("net.tcp.server error during output: %s", errorString.String())
}

func (ts *TCPServer) Stop() {
	if ts.cancel != nil {
		defer ts.cancel()
	}
	if ts.connectionShutdown != nil {
		ts.connectionShutdown()
	}

	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.listener != nil {
		err := ts.listener.Close()
		if err != nil {
			ts.logger.Error("tcp server close error", "error", err)
		}
	}
	ts.logger.Debug("waiting for connections to close")
	ts.wg.Wait()
	ts.logger.Debug("all connections closed")
}
