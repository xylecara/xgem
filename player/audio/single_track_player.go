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
	songFinished := false

	fmt.Printf("xgem now playing %s. Incase you're lost, type \"help\"\n", os.Args[1])
	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	ctrl := &beep.Ctrl{Streamer: streamer, Paused: false}
	volume := &effects.Volume{
		Streamer: ctrl,
		Base:     2,
		Volume:   0,
		Silent:   false,
	}

	done := make(chan bool)

	player := &AudioPlayer{
		songFinished: songFinished,
		playlistMode: false,
		done:         done,

		reader:   reader,
		ctrl:     ctrl,
		volume:   volume,
		streamer: streamer,
		queue:    nil,
		format:   format,
	}

	speaker.Play(beep.Seq(volume, beep.Callback(func() {
		player.songFinished = true
		player.done <- true
	})))

	err := player.AudioControls()
	if err != nil {
		return err
	}

	return nil
}
