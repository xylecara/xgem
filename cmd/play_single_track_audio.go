package cmd

import (
	"os"

	"github.com/xylecara/xgem/audio"
	audioPlayer "github.com/xylecara/xgem/player/audio"

	"github.com/gopxl/beep"
)

func PlaySingleTrackAudio(mediaPath, ext string, streamer beep.StreamSeekCloser, format beep.Format) error {
	soundFile, err := os.Open(mediaPath)
	if err != nil {
		return err
	}
	defer soundFile.Close()

	streamer, format, err = audio.Decoder(soundFile, ext)
	if err != nil {
		return err
	}
	defer streamer.Close()

	err = audioPlayer.SingleTrackAudioPlayer(streamer, format)
	if err != nil {
		return err
	}

	return nil
}