package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gopxl/beep"
	"github.com/xylecara/xgem/cmd"
	"github.com/xylecara/xgem/configs"
	audioPlayer "github.com/xylecara/xgem/player/audio"
)

func main() {
	var streamer beep.StreamSeekCloser
	var format beep.Format
	home, err := os.UserHomeDir() //used by json configs
	if err != nil {
		log.Fatal(err)
	}

	// Temporary initializer, will remove this once i get rid off userConfigs here.
	if err := cmd.Initialize(home); err != nil {
		log.Fatal(err)
	}
	
	configsJSONPath := filepath.Join(home, ".xgem", "configs.json")
	userConfigs, err := configs.Read(configsJSONPath)
	if err != nil {
		log.Fatal(err)
	}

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
	case "playlist":
		if len(os.Args) < 3 {
			switch userConfigs.PlaylistMode {
			case "audio":
				err := audioPlayer.MultiTrackAudioPlayer(streamer, format)
				if err != nil {
					log.Fatal(err)
				}

			case "video":
				err := cmd.PlaylistVideo(userConfigs, workDir, false)
				if err != nil {
					log.Fatal(err)
				}

			default:
				fmt.Println("Unknown playlist mode, fix that up first in the settings or explicitly call the \"video\" or \"audio\" arguments after playlist.")
			}
		} else {
		switch os.Args[2] {
			case "audio":
				err := audioPlayer.MultiTrackAudioPlayer(streamer, format)
				if err != nil {
					log.Fatal(err)
				}
	
			case "video":
				err := cmd.PlaylistVideo(userConfigs, workDir, false)
				if err != nil {
					log.Fatal(err)
				}
	
			default:
				fmt.Println("Unknown playlist mode.")
			}
		}

	case "init":
		err := cmd.Initialize(home)
		if err != nil {
			log.Fatal(err)
		}

	case "settings":
		err := cmd.Settings(configsJSONPath)
		if err != nil {
			log.Fatal(err)
		}

	default:
		if ext == "" { 
			if err := cmd.FolderPlayer(userConfigs, workDir, streamer, format); err != nil {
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
				err := cmd.PlaySingleVideo(configsJSONPath, workDir, mediaPath)
				if err != nil {
					log.Fatal(err)
				}
			}
		}
	}
}
