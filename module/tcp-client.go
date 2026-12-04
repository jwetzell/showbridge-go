package module

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/jwetzell/showbridge-go/routing"
)

func init() {
	RegisterModule(ModuleRegistration{
		Type:        "net.tcp.client",
		Title:       "TCP Client",
		Description: "Connects to the specified TCP server using the provided host and port",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"host": {
					Title:       "Host",
					Description: "the hostname or IP address of the TCP server to connect to",
					Type:        "string",
				},
				"port": {
					Title:       "Port",
					Description: "the port of the TCP server to connect to",
					Type:        "integer",
					Minimum:     jsonschema.Ptr[float64](1),
					Maximum:     jsonschema.Ptr[float64](65535),
				},
				"framer": {
					Ref: "https://showbridge.io/framer.schema.json",
				},
			},
			Required:             []string{"host", "port", "framer"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(moduleConfig config.ModuleConfig) (routing.Module, error) {
			moduleParams := moduleConfig.Params
			hostString, err := moduleParams.GetString("host")
			if err != nil {
				return nil, fmt.Errorf("net.tcp.client host error: %w", err)
			}

			portNum, err := moduleParams.GetInt("port")
			if err != nil {
				return nil, fmt.Errorf("net.tcp.client port error: %w", err)
			}

			addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", hostString, uint16(portNum)))
			if err != nil {
				return nil, err
			}

			framerConfigRaw, ok := moduleParams["framer"]
			if !ok {
				return nil, fmt.Errorf("net.tcp.client framer config not found")
			}

			framerConfig, err := framer.AnyToFramerConfig(framerConfigRaw)
			if err != nil {
				return nil, fmt.Errorf("net.tcp.client framer config invalid: %w", err)
			}

			framerRegistration, ok := framer.GetFramerRegistration(framerConfig.Type)
			if !ok {
				return nil, fmt.Errorf("net.tcp.client unknown framer type: %s", framerConfig.Type)
			}

			inFramer, err := framerRegistration.New(framerConfig)

			if err != nil {
				return nil, fmt.Errorf("net.tcp.client error creating inFramer: %w", err)
			}

			return &TCPClient{inFramer: inFramer, framerConfig: framerConfig, framerRegistration: framerRegistration, Addr: addr, config: moduleConfig, logger: CreateLogger(moduleConfig)}, nil
		},
	})
}

type TCPClient struct {
	config             config.ModuleConfig
	framerRegistration framer.FramerRegistration
	framerConfig       config.FramerConfig
	inFramer           framer.Framer
	outFramedWriter    *framer.FramedWriter
	conn               *net.TCPConn
	ctx                context.Context
	router             routing.Router
	Addr               *net.TCPAddr
	logger             *slog.Logger
	cancel             context.CancelFunc
	mu                 sync.Mutex
}

func (tc *TCPClient) Start(ctx context.Context, router routing.Router) error {
	tc.logger.Debug("running")
	tc.mu.Lock()
	tc.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	tc.ctx = moduleContext
	tc.cancel = cancel
	tc.mu.Unlock()

CONNECT_RETRY:
	for tc.ctx.Err() == nil {
		err := tc.SetupConn()
		if err != nil {
			if tc.ctx.Err() != nil {
				break CONNECT_RETRY
			}
			tc.logger.Error("connection error", "error", err.Error())
			time.Sleep(time.Second * 2)
			continue
		}

		buffer := make([]byte, 1024)

	READ:
		for tc.ctx.Err() == nil {
			err := tc.conn.SetReadDeadline(time.Now().Add(time.Millisecond * 200))
			if err != nil {
				tc.logger.Error("tcp client set read deadline error", "error", err)
				continue
			}
			byteCount, err := tc.conn.Read(buffer)

			if err != nil {
				opErr, ok := err.(*net.OpError)
				if ok {
					// NOTE(jwetzell) we hit deadline
					if opErr.Timeout() {
						continue
					}
				}
				if errors.Is(err, net.ErrClosed) {
					break CONNECT_RETRY
				}
				break READ
			}

			if tc.inFramer != nil {
				if byteCount > 0 {
					messages := tc.inFramer.Decode(buffer[0:byteCount])
					for _, message := range messages {
						if tc.router != nil {
							contextWriter := routing.NewContextWriter(tc.outFramedWriter)
							contextWithWriter := context.WithValue(tc.ctx, routing.WriterContextKey, contextWriter)
							tc.router.HandleInput(contextWithWriter, tc.config.Id, message)
						} else {
							tc.logger.Error("input received but no input handler is configured")
						}
					}
				}
			}
		}
	}
	<-tc.ctx.Done()
	tc.logger.Debug("done")
	return nil
}

func (tc *TCPClient) SetupConn() error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	client, err := net.DialTCP("tcp", nil, tc.Addr)
	if err != nil {
		return fmt.Errorf("net.tcp.client connection error: %w", err)
	}
	tc.conn = client

	framerInstance, err := tc.framerRegistration.New(tc.framerConfig)
	if err != nil {
		return fmt.Errorf("net.tcp.client error creating new framer for conn: %w", err)
	}
	tc.outFramedWriter = framer.NewFramedWriter(client, framerInstance)
	return err
}

func (tc *TCPClient) Write(ctx context.Context, data []byte) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.conn == nil {
		return errors.New("net.tcp.client client is not setup")
	}
	_, err := tc.outFramedWriter.Write(data)
	return err
}

func (tc *TCPClient) Stop() {
	if tc.cancel != nil {
		defer tc.cancel()
	}
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.conn != nil {
		err := tc.conn.Close()
		if err != nil {
			tc.logger.Error("tcp client close error", "error", err)
		}
	}

	if tc.inFramer != nil {
		tc.inFramer.Clear()
	}
}
