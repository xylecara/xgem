package cmd

import (
	"fmt"
	"os"
	
	"github.com/gopxl/beep"
	"github.com/xylecara/xgem/configs"
	audioPlayer "github.com/xylecara/xgem/player/audio"
)

func FolderPlayer(configsJSONPath string, workDir string, streamer beep.StreamSeekCloser, format beep.Format) error {
	userConfigs, err := configs.Read(configsJSONPath)
	if err != nil {
		return err
	}

	if len(os.Args) < 3 {
		switch userConfigs.PlaylistMode {
		case "audio":
			err := audioPlayer.FolderAudioPlayer(streamer, format)
			if err != nil {
				return err
			}

		case "video":
			err := PlaylistVideo(userConfigs, workDir, true)
			if err != nil {
				return err
			}

		default:
			fmt.Println("Unknown playlist mode, fix that up first in the settings or explicitly call the \"video\" or \"audio\" arguments after playlist.")
		}
	} else {
		switch os.Args[2] {
		case "audio":
			err := audioPlayer.FolderAudioPlayer(streamer, format)
			if err != nil {
				return err
			}

		case "video":
			err := PlaylistVideo(userConfigs, workDir, true)
			if err != nil {
				return err
			}
			
		default:
			fmt.Println("Unknown playlist mode.")
		}
	}

	return nil
}