//go:build cgo

package module

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/jwetzell/showbridge-go/routing"
	"go.bug.st/serial"
)

func init() {
	RegisterModule(ModuleRegistration{
		Type:        "serial.client",
		Title:       "Serial Client",
		Description: "Opens a serial port with the specified settings and handles framed messages",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"port": {
					Title:       "Port",
					Description: "the name of the serial port to connect to",
					Type:        "string",
				},
				"baudRate": {
					Title:       "Baud Rate",
					Description: "the baud rate to use when connecting to the serial port",
					Type:        "integer",
				},
				"framer": {
					Ref: "https://showbridge.io/framer.schema.json",
				},
			},
			Required:             []string{"port", "baudRate", "framer"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(moduleConfig config.ModuleConfig) (routing.Module, error) {
			moduleParams := moduleConfig.Params
			portString, err := moduleParams.GetString("port")
			if err != nil {
				return nil, fmt.Errorf("serial.client port error: %w", err)
			}

			framerConfigRaw, ok := moduleParams["framer"]
			if !ok {
				return nil, fmt.Errorf("serial.client framer config not found")
			}

			framerConfig, err := framer.AnyToFramerConfig(framerConfigRaw)
			if err != nil {
				return nil, fmt.Errorf("serial.client framer config invalid: %w", err)
			}

			framerRegistration, ok := framer.GetFramerRegistration(framerConfig.Type)
			if !ok {
				return nil, fmt.Errorf("serial.client unknown framer type: %s", framerConfig.Type)
			}

			inFramer, err := framerRegistration.New(framerConfig)
			if err != nil {
				return nil, fmt.Errorf("serial.client error creating inFramer: %w", err)
			}
			outFramer, err := framerRegistration.New(framerConfig)
			if err != nil {
				return nil, fmt.Errorf("serial.client error creating outFramer: %w", err)
			}

			baudRateInt, err := moduleParams.GetInt("baudRate")
			if err != nil {
				return nil, fmt.Errorf("serial.client baudRate error: %w", err)
			}

			mode := serial.Mode{
				BaudRate: baudRateInt,
			}

			return &SerialClient{config: moduleConfig, Port: portString, inFramer: inFramer, outFramer: outFramer, Mode: &mode, logger: CreateLogger(moduleConfig)}, nil
		},
	})
}

type SerialClient struct {
	config    config.ModuleConfig
	ctx       context.Context
	router    routing.Router
	Port      string
	inFramer  framer.Framer
	outFramer framer.Framer
	Mode      *serial.Mode
	port      serial.Port
	logger    *slog.Logger
	cancel    context.CancelFunc
	mu        sync.Mutex
}

func (sc *SerialClient) SetupPort() error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	port, err := serial.Open(sc.Port, sc.Mode)
	if err != nil {
		return err
	}

	sc.port = port

	return nil
}

func (sc *SerialClient) Start(ctx context.Context, router routing.Router) error {
	sc.logger.Debug("running")
	sc.mu.Lock()
	sc.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	sc.ctx = moduleContext
	sc.cancel = cancel
	sc.mu.Unlock()

	for sc.ctx.Err() == nil {
		err := sc.SetupPort()
		if err != nil {
			if sc.ctx.Err() != nil {
				return nil
			}
			sc.logger.Error("port setup error", "port", sc.Port, "error", err.Error())
			time.Sleep(time.Second * 2)
			continue
		}

		buffer := make([]byte, 1024)
		select {
		case <-sc.ctx.Done():
			return nil
		default:
		READ:
			for sc.ctx.Err() == nil {
				select {
				case <-sc.ctx.Done():
					return nil
				default:
					byteCount, err := sc.port.Read(buffer)

					if err != nil {
						sc.inFramer.Clear()
						break READ
					}

					if sc.inFramer != nil {
						if byteCount > 0 {
							messages := sc.inFramer.Decode(buffer[0:byteCount])
							for _, message := range messages {
								if sc.router != nil {
									sc.router.HandleInput(sc.ctx, sc.config.Id, message)
								} else {
									sc.logger.Error("input received but no router is configured")
								}
							}
						}
					}
				}
			}
		}
	}
	<-sc.ctx.Done()
	sc.logger.Debug("done")
	return nil
}

func (sc *SerialClient) Write(ctx context.Context, data []byte) error {

	if data == nil {
		return errors.New("data cannot be nil")
	}

	_, err := sc.port.Write(sc.outFramer.Encode(data))
	return err
}

func (sc *SerialClient) Stop() {
	if sc.cancel != nil {
		defer sc.cancel()
	}
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.port != nil {
		err := sc.port.Close()
		if err != nil {
			sc.logger.Error("serial client close error", "error", err)
		}
	}

	if sc.inFramer != nil {
		sc.inFramer.Clear()
	}

	if sc.outFramer != nil {
		sc.outFramer.Clear()
	}
}
