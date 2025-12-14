package server

// this server setup code is taken and modified accordingly
// https://github.com/sriniously/go-boilerplate/blob/main/apps/backend/internal/server/server.go

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/saketV8/orbit-go/internal/backend"
	"github.com/saketV8/orbit-go/internal/config"
)

// we need this dependency, in handler func to add or del backend
type Server struct {
	//
	// this is private, as we are calling it in this package only via <StartHTTPServer> fucn
	httpServer *http.Server
	ServerPool *backend.ServerPool
	Config     *config.Config
	Strategy   any
}

func (s *Server) SetupHTTPServer(handler http.Handler) {
	s.httpServer = &http.Server{
		Addr:    ":" + strconv.Itoa(s.Config.Server.Port),
		Handler: handler,

		// will support this later
		// ReadTimeout:  time.Duration(s.Config.Server.ReadTimeout) * time.Second,
		// WriteTimeout: time.Duration(s.Config.Server.WriteTimeout) * time.Second,
		// IdleTimeout:  time.Duration(s.Config.Server.IdleTimeout) * time.Second,
	}
}

func (s *Server) StartHTTPServer() error {
	if s.httpServer == nil {
		return fmt.Errorf("HTTP server not started")
	}

	// return s.httpServer.ListenAndServe()
	err := s.httpServer.ListenAndServe()
	if err != nil {
		return err
	}

	// start the healthc check server
	return nil
}

func (s *Server) ShutDownHTTPServer(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("failed to shutdown HTTP server: %w", err)
	}

	return nil
}
