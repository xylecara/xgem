package player

import (
	"bufio"
	"fmt"
	"os"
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

	player := &AudioPlayer{
		songFinished: songFinished,
		playlistMode: false,
		done:         done,

		reader:   reader,
		ctrl:     ctrl,
		streamer: streamer,
		queue: nil,
		format:   format,
	}

	err := player.AudioControls()
	if err != nil {
		return err
	}

	return nil
}
