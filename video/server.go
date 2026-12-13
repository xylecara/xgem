package video

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Server struct {
	CommandChan  chan string
	VideoFiles   []string
	CurrentIdx   int
	PlaylistMode bool
	Autoplay     bool
	HttpServer   *http.Server

	videoFile string
	videoMu   sync.RWMutex
}

// Extra json structs for moving values between the backend and the front end
type CommandEvent struct {
	Command string `json:"command"`
}

type VideoEvent struct {
	IsFinished bool `json:"isFinished"`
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

func (s *Server) commandHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	rc := http.NewResponseController(w)
	for {
		select {
		case <-r.Context().Done():
			return

		case command, ok := <-s.CommandChan:
			if !ok {
				fmt.Println("channel closed")
				return
			}

			payload, err := json.Marshal(CommandEvent{Command: command})
			if err != nil {
				log.Println("marshal error: ", err)
				return
			}

			_, err = fmt.Fprintf(w, "data: %s\n\n", payload)
			if err != nil {
				return
			}

			err = rc.Flush()
			if err != nil {
				return
			}
		}
	}
}

func (s *Server) videoFinished(w http.ResponseWriter, r *http.Request) {
	if !s.PlaylistMode || !s.Autoplay {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	var video VideoEvent
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&video); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if !video.IsFinished {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	if s.CurrentIdx < len(s.VideoFiles)-1 {
		s.CurrentIdx++
		s.SetVideoFile(s.VideoFiles[s.CurrentIdx])
		s.CommandChan <- "rl"
	}

	w.WriteHeader(http.StatusOK)
}

// Entrypoint for all server things, start this up first before all the other functions in this file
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
	mux.HandleFunc("/command/", s.commandHandler)
	mux.HandleFunc("/videoFinished/", s.videoFinished)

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
