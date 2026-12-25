package audio

import (
	"bufio"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/effects"
	"github.com/gopxl/beep/speaker"
	"github.com/xylecara/xgem/audio"
	"github.com/xylecara/xgem/player"
)

// To unify the control system for multi and single track players
type AudioPlayer struct {
	songFinished atomic.Bool
	playlistMode bool

	reader   *bufio.Reader
	ctrl     *beep.Ctrl
	volume   *effects.Volume
	queue    *audio.Queue
	streamer beep.StreamSeekCloser
	format   beep.Format
}

func (p *AudioPlayer) AudioControls() error {
player:
	for {
		commands, err := player.GetInput(p.reader, "> ")
		if err != nil {
			return err
		}

		if p.playlistMode {
			speaker.Lock()
			if currentTrack := p.queue.CurrentTrack; currentTrack >= 0 && currentTrack < len(p.queue.Tracks) {
				p.streamer = p.queue.CurrentStream()
				p.format = p.queue.Tracks[currentTrack].Format
			}
			speaker.Unlock()
		}

		if len(commands) < 1 {
			fmt.Println("> Empty command! Try typing \"help\" or \"h\" to learn about commands.")
		} else {
			switch strings.ToLower(commands[0]) {
			case "exit", "e":
				break player

			case "replay", "rp":
				if p.songFinished.Load() {
					speaker.Lock()

					if p.playlistMode {
						p.queue.Reset()
						p.streamer = p.queue.CurrentStream()
						p.format = p.queue.Tracks[p.queue.CurrentTrack].Format
					} else {
						err := p.streamer.Seek(0)
						if err != nil {
							speaker.Unlock()
							return err
						}
					}
					p.songFinished.Store(false)
					speaker.Unlock()

					p.playToCompletion()
				} else {
					if p.playlistMode {
						fmt.Println("> xgem: The playlist is still playing")
					} else {
						fmt.Println("> xgem: A song is still playing")
					}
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
> pause, ps    -  pauses the song
> play, pl     -  unpauses the song
> replay, rp   -  replays the song when finished
> exit, e      -  exits the program
> forward, f   -  jumps the song forward
> rewind, rw   -  rewinds the song
> ----  PLAYLIST MODE ONLY  ----
> next, n      -  skips the current song
> previous, p  -  returns to the last song in the playlist`)

			case "forward", "f":
				if p.songFinished.Load() {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be abe to forward the song again.")
				} else {
					err := jumpDuration(p.streamer, p.format.SampleRate, 5)
					if err != nil {
						return err
					}
				}

			case "rewind", "rw":
				if p.songFinished.Load() {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be able to rewind the song again.")
				} else {
					err := jumpDuration(p.streamer, p.format.SampleRate, -5)
					if err != nil {
						return err
					}
				}

			case "next", "n":
				if p.playlistMode {
					speaker.Lock()
					currentTrack := p.queue.CurrentTrack
					if currentTrack < len(p.queue.Tracks)-1 {
						nextTrack := currentTrack + 1
						err := p.queue.JumpToTrack(nextTrack)
						if err != nil {
							speaker.Unlock()
							return err
						}
						fromTitle := p.queue.Tracks[currentTrack].Title
						p.streamer = p.queue.CurrentStream()
						p.format = p.queue.Tracks[nextTrack].Format
						speaker.Unlock()
						fmt.Printf("> xgem: skipping to %s from %s\n", p.queue.Tracks[nextTrack].Title, fromTitle)
					} else {
						speaker.Unlock()
						fmt.Println("> xgem: No tracks left to skip.")
					}
				} else {
					fmt.Println("> xgem: You are not in playlist mode to be able to use this command.")
				}

			case "previous", "p":
				if p.playlistMode {
					speaker.Lock()
					currentTrack := p.queue.CurrentTrack
					targetTrack := currentTrack - 1
					restartPlayback := p.songFinished.Load()
					if currentTrack >= len(p.queue.Tracks) {
						targetTrack = len(p.queue.Tracks) - 1
					}

					if targetTrack >= 0 {
						fromTitle := "end of playlist"
						if currentTrack < len(p.queue.Tracks) {
							fromTitle = p.queue.Tracks[currentTrack].Title
						}
						err := p.queue.JumpToTrack(targetTrack)
						if err != nil {
							speaker.Unlock()
							return err
						}
						toTitle := p.queue.Tracks[targetTrack].Title
						p.songFinished.Store(false)
						p.streamer = p.queue.CurrentStream()
						p.format = p.queue.Tracks[targetTrack].Format
						speaker.Unlock()
						fmt.Printf("> xgem: returning to %s from %s\n", toTitle, fromTitle)
						if restartPlayback {
							p.playToCompletion()
						}
					} else {
						speaker.Unlock()
						fmt.Println("> xgem: No tracks left to go back to.")
					}
				} else {
					fmt.Println("> xgem: You are not in playlist mode to be able to use this command.")
				}

			case "increase", "iv":
				if p.songFinished.Load() {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be able to increase volume again.")
				} else {
					if p.volume.Volume >= 3 {
						fmt.Println("> xgem: The song is too loud. You can't increase volume anymore.")
					} else {
						speaker.Lock()
						p.volume.Volume += 0.5
						speaker.Unlock()
					}
				}

			case "decrease", "dv":
				if p.songFinished.Load() {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be able to decrease volume again.")
				} else {
					if p.volume.Volume <= -3 {
						fmt.Println("> xgem: The song is too quiet. You can't decrease volume anymore. You can try \"mute\" or \"m\" to mute the track completely.")
					}
					speaker.Lock()
					p.volume.Volume -= 0.5
					speaker.Unlock()
				}

			case "mute", "m":
				if p.songFinished.Load() {
					fmt.Println("> xgem: The song is finished! Try \"replay\" or \"rp\" to be able to mute the volume again.")
				} else {
					if !p.volume.Silent {
						p.volume.Silent = true
					} else {
						p.volume.Silent = false
					}
				}

			default:
				fmt.Println("> xgem: Unknown command")
			}
		}
	}

	return nil
}

func (p *AudioPlayer) playToCompletion() {
	speaker.Play(beep.Seq(p.volume, beep.Callback(func() {
		p.songFinished.Store(true)
	})))
}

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
