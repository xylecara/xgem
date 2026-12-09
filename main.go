package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/xylecara/xgem/audio"
	playerAudio "github.com/xylecara/xgem/player/audio"
	"github.com/xylecara/xgem/video"

	"github.com/gopxl/beep"
)

func main() {
	var streamer beep.StreamSeekCloser
	var format beep.Format

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments, try again.")
		return
	}

	ext := filepath.Ext(os.Args[1])

	switch os.Args[1] {
	case "playlist":
		err := playerAudio.MultiTrackAudioPlayer(streamer, format)
		if err != nil {
			log.Fatal(err)
		}

	case "init":
		err := initialize()
		if err != nil {
			log.Fatal(err)
		}

	default:
		if ext == "" {
			err := playerAudio.FolderAudioPlayer(streamer, format)
			if err != nil {
				log.Fatal(err)
			}
		} else {
			dir, err := os.Getwd()
			if err != nil {
				log.Fatal(err)
			}

			path := filepath.Join(dir, os.Args[1])

			switch ext {
			case ".wav", ".mp3", ".ogg", ".flac":
				soundFile, err := os.Open(path)
				if err != nil {
					log.Fatal(err)
				}
				defer soundFile.Close()

				streamer, format, err = audio.Decoder(soundFile, ext)
				if err != nil {
					log.Fatal(err)
				}
				defer streamer.Close()

				err = playerAudio.SingleTrackAudioPlayer(streamer, format)
				if err != nil {
					log.Fatal(err)
				}

			case ".mp4", ".webm":
				// Contexts for graceful server shutdowns
				ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
				defer stop()

				server := &video.Server{
					Placeholder: "Server started at a random port",
				}

				serverDone := make(chan error, 1)
				go func() {
					serverDone <- server.StartServer(ctx)
				}()

				var test string
				for {
					fmt.Print("> ")
					fmt.Scan(&test)

					if test == "exit" {
						fmt.Println("Goodbye!")
						stop()
						break
					}
				}

				if err := <-serverDone ; err != nil {
					slog.Error("server exited with error", "err", err)
				}
			}
		}
	}
}
