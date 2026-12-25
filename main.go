package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gopxl/beep"
	"github.com/xylecara/xgem/cmd"
	audioPlayer "github.com/xylecara/xgem/player/audio"
)

func main() {
	var streamer beep.StreamSeekCloser
	var format beep.Format
	home, err := os.UserHomeDir() //used by json configs
	if err != nil {
		log.Fatal(err)
	}
	configsJSON := filepath.Join(home, ".xgem", "configs.json")

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments, try again.")
		return
	}

	ext := filepath.Ext(os.Args[1])
	workDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	mediaPath := filepath.Join(workDir, os.Args[1])

	switch os.Args[1] {
	case "playlist-audio":
		err := audioPlayer.MultiTrackAudioPlayer(streamer, format)
		if err != nil {
			log.Fatal(err)
		}

	case "playlist-video":
		err := cmd.PlaylistVideo(configsJSON, workDir, mediaPath)
		if err != nil {
			log.Fatal(err)
		}

	case "init":
		err := cmd.Initialize(home)
		if err != nil {
			log.Fatal(err)
		}

	case "settings":
		err := cmd.Settings(home)
		if err != nil {
			log.Fatal(err)
		}

	default:
		if ext == "" {
			err := audioPlayer.FolderAudioPlayer(streamer, format)
			if err != nil {
				log.Fatal(err)
			}
		} else {
			switch ext {
			case ".wav", ".mp3", ".ogg", ".flac":
				err := cmd.PlaySingleTrackAudio(mediaPath, ext, streamer, format)
				if err != nil {
					log.Fatal(err)
				}

			case ".mp4", ".webm":
				err := cmd.PlaySingleVideo(configsJSON, workDir, mediaPath)
				if err != nil {
					log.Fatal(err)
				}
			}
		}
	}
}
