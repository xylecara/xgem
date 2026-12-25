package cmd

import (
	"fmt"
	"context"
	"syscall"
	"bufio"
	"os"
	"os/signal"
	"log/slog"

	"github.com/gopxl/beep"
	"github.com/xylecara/xgem/configs"
	audioPlayer "github.com/xylecara/xgem/player/audio"
	videoPlayer "github.com/xylecara/xgem/player/video"
	"github.com/xylecara/xgem/video"
)

func FolderPlayer(userConfigs configs.Configs, workDir string, streamer beep.StreamSeekCloser, format beep.Format) error {
	if len(os.Args) < 3 {
		switch userConfigs.PlaylistMode {
		case "audio":
			err := audioPlayer.FolderAudioPlayer(streamer, format)
			if err != nil {
				return err
			}

		case "video":
		commandChan := make(chan string)
		// Contexts for graceful server shutdowns
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		
		server := &video.Server{
			CommandChan:  commandChan,
			PlaylistMode: true,
			Autoplay: userConfigs.Autoplay,
		}
		
		reader := bufio.NewReader(os.Stdin)
		
		player := &videoPlayer.VideoPlayer{
			CommandChan:  commandChan,
			WorkDir:      workDir,
			PlaylistMode: true,
		
			Reader:  reader,
			Server:  server,
			Stop:    stop,
		}

		mediaPath, err := videoPlayer.FolderVideoPlayer(server)
		if err != nil {
			return err
		}

		server.SetVideoFile(mediaPath)

		bConfig := &video.BrowserConfig{
			Browser: userConfigs.UserBrowser,
		}
	
		browser, tempDir, err := bConfig.OpenBrowser() 
		if err != nil {
			return err
		}
	
		player.Browser = browser
	 	player.TempDir = tempDir
		
		serverDone := make(chan error, 1)
		go func() {
			serverDone <- server.StartServer(ctx)
		}()
	
		err = player.VideoControls()
		if err != nil {
			return err
		}
	
		if err := <-serverDone; err != nil {
			slog.Error("server exited with error", "err", err)
		}

		default:
			fmt.Println("Unknown playlist mode, fix that up first in the settings or explicitly call the \"video\" or \"audio\" arguments after playlist.")
		}
	} else {
		switch os.Args[2] {
		case "audio":
			err := audioPlayer.FolderAudioPlayer(streamer, format)
			if err != nil {
				return err
			}

		case "video":
		commandChan := make(chan string)
		// Contexts for graceful server shutdowns
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		
		server := &video.Server{
			CommandChan:  commandChan,
			PlaylistMode: true,
			Autoplay: userConfigs.Autoplay,
		}
		
		reader := bufio.NewReader(os.Stdin)
		
		player := &videoPlayer.VideoPlayer{
			CommandChan:  commandChan,
			WorkDir:      workDir,
			PlaylistMode: true,
		
			Reader:  reader,
			Server:  server,
			Stop:    stop,
		}

		mediaPath, err := videoPlayer.FolderVideoPlayer(server)
		if err != nil {
			return err
		}

		server.SetVideoFile(mediaPath)

		bConfig := &video.BrowserConfig{
			Browser: userConfigs.UserBrowser,
		}
	
		browser, tempDir, err := bConfig.OpenBrowser() 
		if err != nil {
			return err
		}
	
		player.Browser = browser
	 	player.TempDir = tempDir
		
		serverDone := make(chan error, 1)
		go func() {
			serverDone <- server.StartServer(ctx)
		}()
	
		err = player.VideoControls()
		if err != nil {
			return err
		}
	
		if err := <-serverDone; err != nil {
			slog.Error("server exited with error", "err", err)
		}

		default:
			fmt.Println("Unknown playlist mode.")
		}
	}

	return nil
}