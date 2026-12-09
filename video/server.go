package video

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type Server struct {
	Placeholder string
	HttpServer  *http.Server
}

func (s *Server) shutdownServer() error {
	slog.Info("shutting down server")

	shutownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := s.HttpServer.Shutdown(shutownCtx); err != nil {
		slog.Error("error shutting down HTTP server", "err", err)
		return err
	}

	slog.Info("server shutdown complete")
	return nil
}

func (s *Server) StartServer(ctx context.Context) error {
	fmt.Println(s.Placeholder)

	mux := http.NewServeMux()

	s.HttpServer = &http.Server{
		Addr: ":4321",
		Handler: mux,
	} 

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	frontEndDir := filepath.Join(home, ".xgem", "front-end")

	fileServer := http.FileServer(http.Dir(frontEndDir))

	mux.Handle("/", fileServer)

	go func() {
		err = s.HttpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed){
			slog.Error("HTTP server error", "err", err)
			os.Exit(1)
		}	
	}()

	<-ctx.Done()
	return s.shutdownServer()
}