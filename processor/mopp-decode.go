package processor

import (
	"context"
	"errors"
	"fmt"

	"github.com/jwetzell/morse-go/mopp"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/internal/types"
	"github.com/jwetzell/showbridge-go/routing"
)

func init() {
	RegisterProcessor(ProcessorRegistration{
		Type:        "mopp.decode",
		Title:       "Decode MOPP packet",
		Description: "Decodes bytes into an Morse Over Packet Protocol (MOPP) packet",
		New: func(config config.ProcessorConfig) (routing.Processor, error) {
			return &MOPPDecode{config: config}, nil
		},
	})
}

type MOPPDecode struct {
	config config.ProcessorConfig
}

func (md *MOPPDecode) Process(next routing.ProcessFunc) routing.ProcessFunc {
	return func(ctx context.Context, wrappedPayload routing.WrappedPayload, moduleManager routing.ModuleManager, router routing.Router) (routing.WrappedPayload, error) {
		payload := wrappedPayload.Payload
		payloadBytes, ok := types.GetAnyAsByteSlice(payload)

		if !ok {
			return wrappedPayload, errors.New("mopp.decode processor only accepts a []byte payload")
		}

		if len(payloadBytes) == 0 {
			return wrappedPayload, errors.New("mopp.decode processor can't work on empty []byte")
		}

		moppPacket := &mopp.Packet{}

		err := moppPacket.UnmarshalBinary(payloadBytes)
		if err != nil {
			return wrappedPayload, fmt.Errorf("mopp.decode failed to decode packet: %w", err)
		}

		wrappedPayload.Payload = moppPacket
		return next(ctx, wrappedPayload, moduleManager, router)
	}
}
