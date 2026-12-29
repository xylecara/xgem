package audio

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/effects"
	"github.com/gopxl/beep/speaker"
	"github.com/xylecara/xgem/audio"
	"github.com/xylecara/xgem/player"
)

func MultiTrackAudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	queue := &audio.Queue{}
	reader := bufio.NewReader(os.Stdin)
	targetSampleRate := beep.SampleRate(48000)

	fmt.Println("Initializing playlist mode. Type in a song in the current folder to add in the playlist.\nType in \"help\" or \"h\" if you get lost.")
	speaker.Init(targetSampleRate, targetSampleRate.N(time.Second/10))

initialize:
	for {
		input, err := player.GetInput(reader, "> ")
		if err != nil {
			return err
		}

		switch strings.ToLower(input[0]) {
		case "exit", "e":
			os.Exit(0)

		case "help", "h":
			fmt.Println(`> xgem: Here are the commands for audio playlists:
> Any audio file(.wav, .mp3, .ogg, and .flac only Ex. World.ogg)  -  Adds the audio file to the playlist.
> exit, e                                                         -  Stops the playlist builder and exits the program.
> done, d                                                         -  Finalizes the playlist and starts the player.`)			
			
		case "done", "d":
			break initialize
			
		default:
			switch filepath.Ext(input[0]) {
			case ".mp3", ".wav", ".flac", ".ogg": 
				songFile, err := os.Open(input[0])
				if err != nil {
					fmt.Println("> xgem: That file does not exist.")
					continue
				}
				defer songFile.Close()
				
				streamer, format, err := audio.Decoder(songFile, input[0])
				if err != nil {
					return err
				}
	
				resampled := audio.NewResampledSeekCloser(4, format, targetSampleRate, streamer)
	
				title := strings.TrimSuffix(input[0], filepath.Ext(input[0]))
	
				speaker.Lock()
				queue.Add(
					audio.Track{
						Streamer: resampled,
						Format:   beep.Format{SampleRate: targetSampleRate, NumChannels: format.NumChannels, Precision: format.Precision},
						Title:    title,
					},
				)
				speaker.Unlock()

			default:
				fmt.Println("> xgem: That is not an audio file.")
			}
		}
	}

	queue.TitleSorter()

	fmt.Println("xgem is now playing a playlist. Incase you are lost, type \"help\"")
	ctrl := &beep.Ctrl{Streamer: queue, Paused: false}
	volume := &effects.Volume{
		Streamer: ctrl,
		Base:     2,
		Volume:   0,
		Silent:   false,
	}
	player := &AudioPlayer{
		playlistMode: true,

		reader:   reader,
		ctrl:     ctrl,
		volume:   volume,
		streamer: queue.Tracks[queue.CurrentTrack].Streamer,
		queue:    queue,
		format:   queue.Tracks[queue.CurrentTrack].Format,
	}

	player.playToCompletion()

	err := player.AudioControls()
	if err != nil {
		return err
	}

	return nil
}
