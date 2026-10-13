package player

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
)

func AudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	var commands string
	fmt.Printf("xgem now playing %s. Incase you're lost, type \"help\"\n", os.Args[1])
	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	ctrl := &beep.Ctrl{Streamer: beep.Loop(1, streamer), Paused: false}

	done := make(chan bool)
	speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
		done <- true
	})))
	
	player:
	for {
		fmt.Print("> ")
		fmt.Scanln(&commands)

		switch strings.ToLower(commands) {
		case "exit":
			break player

		case "replay":
			select {
			case <-done:
				done = make(chan bool)
				speaker.Lock()
				err := streamer.Seek(0)
				if err != nil {
					return err
				}
				speaker.Unlock()

				ctrl = &beep.Ctrl{Streamer: beep.Loop(1, streamer), Paused: false}
				speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
					done <- true
				})))

			default:
				fmt.Println("> xgem: A song is still playing")
			}
		
		case "pause":
			if !ctrl.Paused {
				speaker.Lock()
				ctrl.Paused = true
				speaker.Unlock()
			} else {
				fmt.Println("> xgem: The song is already paused")
			}

		case "play":
			if ctrl.Paused {
				speaker.Lock()
				ctrl.Paused = false
				speaker.Unlock()
			} else {
				fmt.Println("> xgem: The song is already playing")
			}

		case "help":
			fmt.Println(`> xgem command list:
> pause  -  pauses the song
> play   -  unpauses the song
> replay -  replays the song when finished
> exit   -  exits the program`)

		default:
			fmt.Println("> xgem: Unknown command")
		}

	}

	return nil
}