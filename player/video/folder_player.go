package video

import (
	"os"

	"github.com/xylecara/xgem/extensions"
	"github.com/xylecara/xgem/video"
)

func FolderVideoPlayer(server *video.Server) (string, error) {
	videoFiles, err := extensions.DirectoryReader(os.Args[1], "video")
	if err != nil {
		return "", err
	}

	for _, videoFile := range videoFiles {
		server.VideoFiles = append(server.VideoFiles, videoFile)
	}
	server.CurrentIdx = 0

	return server.VideoFiles[server.CurrentIdx], nil
}
