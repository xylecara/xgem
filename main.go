package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/xylecara/xgem/audio"
	playerAudio "github.com/xylecara/xgem/player/audio"

	"github.com/gopxl/beep"
)

func main() {
	var streamer beep.StreamSeekCloser
	var format beep.Format

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments, try again.")
		return
	}

	switch os.Args[1] {
	case "playlist":
		err := playerAudio.MultiTrackAudioPlayer(streamer, format)
		if err != nil {
			log.Fatal(err)
		}

	case "init":
		err := initialize()
		if err != nil {
			log.Fatal(err)
		}

	default:
		if filepath.Ext(os.Args[1]) == "" {
			err := playerAudio.FolderAudioPlayer(streamer, format)
			if err != nil {
				log.Fatal(err)
			}
		} else {
			dir, err := os.Getwd()
			if err != nil {
				log.Fatal(err)
			}

			path := filepath.Join(dir, os.Args[1])
			soundFile, err := os.Open(path)
			if err != nil {
				log.Fatal(err)
			}

			streamer, format, err = audio.SingleTrackDecoder(soundFile)
			if err != nil {
				log.Fatal(err)
			}
			defer streamer.Close()

			err = playerAudio.SingleTrackAudioPlayer(streamer, format)
			if err != nil {
				log.Fatal(err)
			}
		}
	}
}
