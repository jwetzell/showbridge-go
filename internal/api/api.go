package api

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/schema"
)

type ApiServer struct {
	config             config.ApiConfig
	serverMu           sync.Mutex
	server             *http.Server
	logger             *slog.Logger
	configurableRouter config.Configurable
}

func NewApiServer(configurableRouter config.Configurable) *ApiServer {
	return &ApiServer{
		configurableRouter: configurableRouter,
		logger:             slog.Default().With("component", "api"),
	}
}

func (as *ApiServer) Start(config config.ApiConfig) {
	as.config = config
	if !as.config.Enabled {
		as.logger.Warn("not enabled")
		return
	}
	as.logger.Debug("starting", "port", as.config.Port)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", as.handleHealthHTTP)
	mux.HandleFunc("/api/v1/config", as.handleConfigHTTP)
	mux.HandleFunc("/config.schema.json", handleSchema(&schema.ConfigSchema))
	mux.HandleFunc("/routes.schema.json", handleSchema(&schema.RoutesConfigSchema))
	mux.HandleFunc("/modules.schema.json", handleSchema(schema.GetModulesSchema()))
	mux.HandleFunc("/processors.schema.json", handleSchema(schema.GetProcessorsSchema()))
	mux.HandleFunc("/framer.schema.json", handleSchema(schema.GetFramerSchema()))

	as.serverMu.Lock()
	defer as.serverMu.Unlock()
	as.server = &http.Server{
		Addr:              fmt.Sprintf(":%d", as.config.Port),
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           mux,
	}

	go func() {
		err := as.server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			as.logger.Error("server error", "error", err)
		}
	}()
}

func (as *ApiServer) Stop() {
	if as.server == nil {
		return
	}
	as.serverMu.Lock()
	defer as.serverMu.Unlock()
	if as.server != nil {
		apiShutdownCtx, apiShutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer apiShutdownCancel()
		err := as.server.Shutdown(apiShutdownCtx)
		if err != nil {
			as.logger.Error("error shutting down server", "error", err)
		}
		as.server = nil
	}
	as.logger.Debug("done")
}

func (as *ApiServer) handleHealthHTTP(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
	default:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (as *ApiServer) handleConfigHTTP(w http.ResponseWriter, req *http.Request) {

	switch req.Method {
	case http.MethodGet:
		configJSON, err := json.Marshal(as.configurableRouter.GetRunningConfig())
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		w.Write(configJSON)
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
	default:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleSchema(schema *jsonschema.Schema) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		switch req.Method {
		case http.MethodGet:
			schemaJSON, err := json.Marshal(schema)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Content-Type", "application/json")
			w.Write(schemaJSON)
		case http.MethodOptions:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusOK)
		default:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}
