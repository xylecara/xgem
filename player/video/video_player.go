package video

import (
	"bufio"
	"context"
	"fmt"
	"strings"

	"github.com/xylecara/xgem/player"
	"github.com/xylecara/xgem/video"
)

type VideoPlayer struct {
	CommandChan  chan string
	PlaylistMode bool

	Reader *bufio.Reader
	Server *video.Server
	Stop   context.CancelFunc
}

func (p *VideoPlayer) VideoControls() error {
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
				p.Stop()
				break player

			default:
				fmt.Println("> xgem: Unknown command")
			}
		}
	}

	return nil
}
