package video

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xylecara/xgem/player"
	"github.com/xylecara/xgem/video"
)

type VideoPlayer struct {
	CommandChan  chan string
	WorkDir      string
	TempDir	     string
	PlaylistMode bool

	Reader  *bufio.Reader
	Server  *video.Server
	Stop    context.CancelFunc
	Browser *exec.Cmd
}

func (p *VideoPlayer) VideoControls() error {
fmt.Println("Video player is now starting! Type in \"help\" or \"h\" if you get lost.")
player:
	for {
		command, err := player.GetInput(p.Reader, "> ")
		if err != nil {
			return err
		}

		if len(command) < 1 {
			fmt.Println("> xgem: Empty command! Try typing \"help\" or \"h\" to learn about commands.")
		} else {
			switch strings.ToLower(command[0]) {
			case "exit", "e":
				fmt.Println("> Exiting...")
				p.Browser.Process.Kill()
				os.RemoveAll(p.TempDir)
				p.Stop()
				break player

			case "help", "h":
				fmt.Println(`> xgem: Here are the commands for the video player:
> exit, e      -  Exits the program.
> change, c    -  Changes the current video.
> next, n      -  Goes to the next video.
> previous, p  -  Goes to the previous video.
> rl           -  Reloads the browser.
> pl           -  Plays/Unpauses the video.
> ps           -  Pauses the video.
> f            -  Moves the video forward by 5 seconds.
> rw           -  Rewinds the video backwards by 5 seconds.`)

			case "change", "c":
				fmt.Println("> xgem: type in a video to change the current one")
				for {
					command, err = player.GetInput(p.Reader, "> change: ")
					if err != nil {
						return err
					}
					if len(command) < 1 {
						fmt.Println("> xgem: Empty commnd! Type in an actual video file(.mp4 or .webm).")
					} else {
						p.Server.SetVideoFile(filepath.Join(p.WorkDir, command[0]))
						fmt.Println("> xgem: Video successfully changed!")
						break
					}
				}

			case "next", "n":
				if !p.PlaylistMode {
					fmt.Println("> xgem: Feature exclusive to playlist mode.")
					continue player
				}

				if p.Server.CurrentIdx < len(p.Server.VideoFiles)-1 {
					p.Server.CurrentIdx++
					p.Server.SetVideoFile(p.Server.VideoFiles[p.Server.CurrentIdx])
					p.CommandChan <- "rl"
				} else {
					fmt.Println("> xgem: No more videos left to go next.")
				}

			case "previous", "p":
				if !p.PlaylistMode {
					fmt.Println("> xgem: Feature exclusive to playlist mode.")
					continue player
				}

				if p.Server.CurrentIdx > 0 {
					p.Server.CurrentIdx--
					p.Server.SetVideoFile(filepath.Join(p.Server.VideoFiles[p.Server.CurrentIdx]))
					p.CommandChan <- "rl"
				} else {
					fmt.Println("> xgem: No more videos left to go next.")
				}

			case "rl", "pl", "ps", "f", "rw":
				p.CommandChan <- command[0]

			default:
				fmt.Println("> xgem: Unknown command")
			}
		}
	}

	return nil
}
