package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/xylecara/xgem/audio"
	"github.com/xylecara/xgem/configs"
	audioPlayer "github.com/xylecara/xgem/player/audio"
	videoPlayer "github.com/xylecara/xgem/player/video"
	"github.com/xylecara/xgem/video"

	"github.com/gopxl/beep"
)

func main() {
	var streamer beep.StreamSeekCloser
	var format beep.Format
	home, err := os.UserHomeDir() //used by json configs
	if err != nil {
		log.Fatal(err)
	}
	configsJSON := filepath.Join(home, ".xgem", "configs.json")
	
	

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments, try again.")
		return
	}

	ext := filepath.Ext(os.Args[1])
	WorkDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	mediaPath := filepath.Join(WorkDir, os.Args[1])

	switch os.Args[1] {
	case "playlist-audio":
		err := audioPlayer.MultiTrackAudioPlayer(streamer, format)
		if err != nil {
			log.Fatal(err)
		}

	case "playlist-video":
		userConfigs, err := configs.Read(configsJSON)
		if err != nil {
			log.Fatal(err)
		}
		commandChan := make(chan string)
		// Contexts for graceful server shutdowns
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		server := &video.Server{
			CommandChan:  commandChan,
			PlaylistMode: true,
		}

		reader := bufio.NewReader(os.Stdin)

		player := &videoPlayer.VideoPlayer{
			CommandChan:  commandChan,
			WorkDir:      WorkDir,
			PlaylistMode: true,

			Reader:  reader,
			Server:  server,
			Stop:    stop,
		}

		mediaPath, err = videoPlayer.VideoPlaylist(WorkDir, player.Reader, server)
		if err != nil {
			log.Fatal(err)
		}

		server.SetVideoFile(mediaPath)

		bConfig := &video.BrowserConfig{
			Browser: userConfigs.UserBrowser,
		}

		browser, tempDir, err := bConfig.OpenBrowser() 
		if err != nil {
			log.Fatal(err)
		}

		player.Browser = browser
	 	player.TempDir = tempDir

		serverDone := make(chan error, 1)
		go func() {
			serverDone <- server.StartServer(ctx)
		}()

		err = player.VideoControls()
		if err != nil {
			log.Fatal(err)
		}

		if err := <-serverDone; err != nil {
			slog.Error("server exited with error", "err", err)
		}

	case "init":
		err := initialize()
		if err != nil {
			log.Fatal(err)
		}

	default:
		if ext == "" {
			err := audioPlayer.FolderAudioPlayer(streamer, format)
			if err != nil {
				log.Fatal(err)
			}
		} else {
			switch ext {
			case ".wav", ".mp3", ".ogg", ".flac":
				soundFile, err := os.Open(mediaPath)
				if err != nil {
					log.Fatal(err)
				}
				defer soundFile.Close()

				streamer, format, err = audio.Decoder(soundFile, ext)
				if err != nil {
					log.Fatal(err)
				}
				defer streamer.Close()

				err = audioPlayer.SingleTrackAudioPlayer(streamer, format)
				if err != nil {
					log.Fatal(err)
				}

			case ".mp4", ".webm":
				userConfigs, err := configs.Read(configsJSON)
				if err != nil {
					log.Fatal(err)
				}
				
				commandChan := make(chan string)
				// Contexts for graceful server shutdowns
				ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
				defer stop()

				server := &video.Server{
					CommandChan:  commandChan,
					Autoplay:     false,
					PlaylistMode: false,
				}
				server.SetVideoFile(mediaPath)

				serverDone := make(chan error, 1)
				go func() {
					serverDone <- server.StartServer(ctx)
				}()

				bConfig := &video.BrowserConfig{
					Browser: userConfigs.UserBrowser,
				}
		
				browser, tempDir, err := bConfig.OpenBrowser() 
				if err != nil {
					log.Fatal(err)
				}

				reader := bufio.NewReader(os.Stdin)

				player := &videoPlayer.VideoPlayer{
					CommandChan:  commandChan,
					WorkDir:      WorkDir,
					PlaylistMode: false,

					Reader:  reader,
					Server:  server,
					Stop:    stop,
					Browser: browser,
					TempDir: tempDir,
				}

				err = player.VideoControls()
				if err != nil {
					log.Fatal(err)
				}

				if err := <-serverDone; err != nil {
					slog.Error("server exited with error", "err", err)
				}
			}
		}
	}
}
