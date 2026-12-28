package cmd

import (
	"context"
	"syscall"
	"bufio"
	"os"
	"os/signal"
	"log/slog"

	"github.com/xylecara/xgem/video"
	"github.com/xylecara/xgem/configs"
	videoPlayer "github.com/xylecara/xgem/player/video"
)


func PlaylistVideo(userConfigs configs.Configs, workDir string, folderMode bool) error {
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

	if folderMode {
		mediaPath, err := videoPlayer.FolderVideoPlayer(server)
		if err != nil {
			return err
		}
		server.SetVideoFile(mediaPath)
		
	} else {
		mediaPath, err := videoPlayer.VideoPlaylist(workDir, player.Reader, server)
		if err != nil {
			return err
		}
		server.SetVideoFile(mediaPath)
	}

	bConfig := &video.BrowserConfig{
		Browser: userConfigs.UserBrowser,
	}

	browser, tempDir, err := bConfig.OpenBrowser(userConfigs) 
	if err != nil {
		return err
	}

	// These are added here instead of inside the struct player struct
	// because the browser will fire up before you finish putting videos
	// in the playlist mode prompt.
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

	return nil
}