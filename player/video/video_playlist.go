package video

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xylecara/xgem/player"
	"github.com/xylecara/xgem/video"
)

func VideoPlaylist(workDir string, reader *bufio.Reader, server *video.Server) (string, error) {
	files, err := os.ReadDir(workDir)
	if err != nil {
		return "", err
	}

	available := make(map[string]struct{})
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		fileExt := filepath.Ext(file.Name())

		if strings.EqualFold(fileExt, ".mp4") || strings.EqualFold(fileExt, ".webm") {
			available[file.Name()] = struct{}{}
		}
	}

	fmt.Println("Initializing playlist mode, type in a vide file to play. Type in \"help\" or \"h\" if you get lost.")
playlist:
	for {
		input, err := player.GetInput(reader, "> ")
		if err != nil {
			return "", err
		}

		switch strings.ToLower(input[0]) {
		case "exit", "e":
			os.Exit(0)
			
		case "help", "h":
			fmt.Println(`> xgem: Here are the commands you can do here:
> Any video file(.mp4 or .webm only Ex. hello.mp4)  -  Adds a video to the playlist.
> exit, e                                           -  Stops building the playlist and exits the program.
> done, d                                           -  Finalizes the playlist and starts the player.
> autoplay, ap                                      -  Turns autoplay on or off.`)
			continue
			
		case "done", "d":
			break playlist

		case "autoplay", "ap":
			if !server.Autoplay {
				server.Autoplay = true
				fmt.Println("> xgem: Autoplay enabled!")
			} else {
				server.Autoplay = false
				fmt.Println("> xgem: Autoplay disabled!")
			}

			continue
		}

		_, exists := available[input[0]]
		if !exists {
			fmt.Printf("> xgem: %s is not a video file", input[0])
			continue
		}

		server.VideoFiles = append(server.VideoFiles, filepath.Join(workDir, input[0]))
	}
	fmt.Println("All done! Starting video player...")
	server.CurrentIdx = 0

	return server.VideoFiles[server.CurrentIdx], nil
}
