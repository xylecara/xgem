package video

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Server struct {
	HttpServer *http.Server

	videoFile string
	videoMu   sync.RWMutex
}

// Handle functions

func (s *Server) streamVideo(w http.ResponseWriter, r *http.Request) {
	path := s.GetVideoFile()
	if path == "" {
		http.Error(w, "No video selected", http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, path)
}

func (s *Server) StartServer(ctx context.Context) error {
	mux := http.NewServeMux()

	s.HttpServer = &http.Server{
		Addr:    ":4321",
		Handler: mux,
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	frontEndDir := filepath.Join(home, ".xgem", "front-end")

	fileServer := http.FileServer(http.Dir(frontEndDir))

	mux.Handle("/", fileServer)
	mux.HandleFunc("/stream/", s.streamVideo)

	go func() {
		err = s.HttpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	return s.shutdownServer()
}

// Server functions unrelated to handlers

func (s *Server) shutdownServer() error {
	slog.Info("shutting down server")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := s.HttpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("error shutting down HTTP server", "err", err)
		return err
	}

	slog.Info("server shutdown complete")
	return nil
}

func (s *Server) SetVideoFile(path string) {
	s.videoMu.Lock()
	s.videoFile = path
	s.videoMu.Unlock()
}

func (s *Server) GetVideoFile() string {
	s.videoMu.RLock()
	defer s.videoMu.RUnlock()
	return s.videoFile
}
