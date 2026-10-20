package player

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
)

func SingleTrackAudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	reader := bufio.NewReader(os.Stdin)
	songFinished := false

	fmt.Printf("xgem now playing %s. Incase you're lost, type \"help\"\n", os.Args[1])
	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	ctrl := &beep.Ctrl{Streamer: beep.Loop(1, streamer), Paused: false}

	done := make(chan bool)
	speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
		songFinished = true
		done <- true
	})))

player:
	for {
		commands, err := GetInput(reader, "> ")
		if err != nil {
			return err
		}

		if len(commands) < 1 {
			fmt.Println("> Empty command! Try typing \"help\" or \"h\" to learn about commands.")
		} else {
			switch strings.ToLower(commands[0]) {
			case "exit", "e":
				break player

			case "replay", "rp":
				select {
				case <-done:
					songFinished = false
					done = make(chan bool)
					speaker.Lock()
					err := streamer.Seek(0)
					if err != nil {
						return err
					}
					speaker.Unlock()

					ctrl = &beep.Ctrl{Streamer: beep.Loop(1, streamer), Paused: false}
					speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
						songFinished = true
						done <- true
					})))

				default:
					fmt.Println("> xgem: A song is still playing")
				}

			case "pause", "ps":
				if !ctrl.Paused {
					speaker.Lock()
					ctrl.Paused = true
					speaker.Unlock()
				} else {
					fmt.Println("> xgem: The song is already paused")
				}

			case "play", "pl":
				if ctrl.Paused {
					speaker.Lock()
					ctrl.Paused = false
					speaker.Unlock()
				} else {
					fmt.Println("> xgem: The song is already playing")
				}

			case "help", "h":
				fmt.Println(`> xgem command list:
> pause, ps  -  pauses the song
> play, pl   -  unpauses the song
> replay, rp -  replays the song when finished
> exit, e    -  exits the program
> forward, f -  jumps the song forward
> rewind, rw  -  rewinds the song`)

			case "forward", "f":
				if songFinished {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be abe to forward the song again.")
				} else {
					err := jumpDuration(streamer, format.SampleRate, 5)
					if err != nil {
						return err
					}
				}

			case "rewind", "rw":
				if songFinished {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be able to rewind the song again.")
				} else {
					err := jumpDuration(streamer, format.SampleRate, -5)
					if err != nil {
						return err
					}
				}

			default:
				fmt.Println("> xgem: Unknown command")
			}
		}
	}

	return nil
}

// helper function for jumping audio
func jumpDuration(streamer beep.StreamSeekCloser, sampleRate beep.SampleRate, timeskip int) error {
	currentPos := streamer.Position()

	duration := time.Duration(timeskip) * time.Second

	timeJump := sampleRate.N(duration)

	targetPos := currentPos + timeJump
	if targetPos < 0 {
		targetPos = 0
	} else if targetPos > streamer.Len() {
		targetPos = streamer.Len()
	}

	return streamer.Seek(targetPos)
}
