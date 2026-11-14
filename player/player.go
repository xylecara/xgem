package player

import (
	"bufio"
	"fmt"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/xylecara/xgem/audio"
)

// To unify the control system for multi and single track players
type AudioPlayer struct {
	songFinished bool
	playlistMode bool
	done         chan bool

	reader   *bufio.Reader
	ctrl     *beep.Ctrl
	queue    *audio.Queue
	streamer beep.StreamSeekCloser
	format   beep.Format
}

func (p *AudioPlayer) AudioControls() error {
	var currentTrack int

	if p.playlistMode {
		currentTrack = p.queue.CurrentTrack
	}

player:
	for {
		if p.playlistMode {
			if currentTrack != p.queue.CurrentTrack {
				p.streamer = p.queue.CurrentStream()
				currentTrack = p.queue.CurrentTrack
			}
		}

		commands, err := GetInput(p.reader, "> ")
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
				case <-p.done:
					p.songFinished = false
					p.done = make(chan bool)
					speaker.Lock()
					err := p.streamer.Seek(0)
					if err != nil {
						return err
					}
					speaker.Unlock()

					p.ctrl = &beep.Ctrl{Streamer: beep.Loop(1, p.streamer), Paused: false}
					speaker.Play(beep.Seq(p.ctrl, beep.Callback(func() {
						p.songFinished = true
						p.done <- true
					})))

				default:
					fmt.Println("> xgem: A song is still playing")
				}

			case "pause", "ps":
				if !p.ctrl.Paused {
					speaker.Lock()
					p.ctrl.Paused = true
					speaker.Unlock()
				} else {
					fmt.Println("> xgem: The song is already paused")
				}

			case "play", "pl":
				if p.ctrl.Paused {
					speaker.Lock()
					p.ctrl.Paused = false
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
				if p.songFinished {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be abe to forward the song again.")
				} else {
					err := jumpDuration(p.streamer, p.format.SampleRate, 5)
					if err != nil {
						return err
					}
				}

			case "rewind", "rw":
				if p.songFinished {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be able to rewind the song again.")
				} else {
					err := jumpDuration(p.streamer, p.format.SampleRate, -5)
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

/*
func (p *AudioPlayer) MultiTrackAudioControls() error {
player:
	for {
		commands, err := GetInput(p.reader, "> ")
		if err != nil {
			return err
		}

		if len(commands) < 1 {
			fmt.Println("> Empty command! Try typing \"help\" or \"h\" to learn about commands.")
		} else {
			switch strings.ToLower(commands[0]) {
			case "exit", "e":
				break player

			case "", "":


			case "", "":


			case "", "":


			case "", "":


			case "", "":


			}
		}
	}

	return nil
}*/

// helper function for jumping audio
func jumpDuration(streamer beep.StreamSeekCloser, sampleRate beep.SampleRate, timeskip int) error {
	speaker.Lock()
	defer speaker.Unlock()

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
