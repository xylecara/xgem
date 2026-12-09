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
)

func MultiTrackAudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	queue := &audio.Queue{}
	reader := bufio.NewReader(os.Stdin)
	targetSampleRate := beep.SampleRate(48000)

	fmt.Println("Initializing playlist mode. Type in a song in the current folder to add in the playlist")
	speaker.Init(targetSampleRate, targetSampleRate.N(time.Second/10))

initialize:
	for {
		var input string
		fmt.Print("> ")
		fmt.Scan(&input)

		switch strings.ToLower(input) {
		case "exit":
			os.Exit(0)
		case "done":
			break initialize
		default:
			songFile, err := os.Open(input)
			if err != nil {
				return err
			}
			defer songFile.Close()

			streamer, format, err := audio.Decoder(songFile, input)
			if err != nil {
				return err
			}

			resampled := audio.NewResampledSeekCloser(4, format, targetSampleRate, streamer)

			title := strings.TrimSuffix(input, filepath.Ext(input))

			speaker.Lock()
			queue.Add(
				audio.Track{
					Streamer: resampled,
					Format:   beep.Format{SampleRate: targetSampleRate, NumChannels: format.NumChannels, Precision: format.Precision},
					Title:    title,
				},
			)
			speaker.Unlock()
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
