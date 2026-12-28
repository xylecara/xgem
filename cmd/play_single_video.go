package cmd

import (
	"context"
	"bufio"
	"syscall"
	"os"
	"os/signal"
	"log/slog"

	"github.com/xylecara/xgem/configs"
	"github.com/xylecara/xgem/video"
	videoPlayer "github.com/xylecara/xgem/player/video"
)

func PlaySingleVideo(configsJSON, workDir, mediaPath string) error {
	userConfigs, err := configs.Read(configsJSON)
	if err != nil {
		return err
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

	browser, tempDir, err := bConfig.OpenBrowser(userConfigs) 
	if err != nil {
		return err
	}

	reader := bufio.NewReader(os.Stdin)

	player := &videoPlayer.VideoPlayer{
		CommandChan:  commandChan,
		WorkDir:      workDir,
		PlaylistMode: false,

		Reader:  reader,
		Server:  server,
		Stop:    stop,
		Browser: browser,
		TempDir: tempDir,
	}

	err = player.VideoControls()
	if err != nil {
		return err
	}

	if err := <-serverDone; err != nil {
		slog.Error("server exited with error", "err", err)
	}

	return nil
}