package audio

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/effects"
	"github.com/gopxl/beep/speaker"
)

func SingleTrackAudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("xgem now playing %s. Incase you're lost, type \"help\"\n", os.Args[1])
	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	ctrl := &beep.Ctrl{Streamer: streamer, Paused: false}
	volume := &effects.Volume{
		Streamer: ctrl,
		Base:     2,
		Volume:   0,
		Silent:   false,
	}

	player := &AudioPlayer{
		playlistMode: false,

		reader:   reader,
		ctrl:     ctrl,
		volume:   volume,
		streamer: streamer,
		queue:    nil,
		format:   format,
	}

	player.playToCompletion()

	err := player.AudioControls()
	if err != nil {
		return err
	}

	return nil
}
