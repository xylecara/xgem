package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/xylecara/xgem/configs"
	"github.com/xylecara/xgem/player"
)

func Settings(jsonPath string) error {
	reader := bufio.NewReader(os.Stdin)

	currentConfigs, err := configs.Read(jsonPath)
	if err != nil {
		return err
	}
	
	newConfigs := &configs.Configs{
		UserBrowser: currentConfigs.UserBrowser,
		Autoplay: currentConfigs.Autoplay,
		PlaylistMode: currentConfigs.PlaylistMode,
	}

fmt.Println("What would you like to change?(if lost enter \"help\" or \"h\")")
configCli:
	for {
		command, err := player.GetInput(reader, "> ")
		if err != nil {
			return err
		}

		if len(command) < 1 {
			fmt.Println("> xgem: Empty command! Try typing \"help\" or \"h\" to learn about commands.")
		} else {
			switch strings.ToLower(command[0]) {
			case "help", "h":
				fmt.Println(`> xgem command list:
> help, h         -  shows all the available cmmands
>
> save, s         -  saves whatever you have changed in the setttings
>
> browser, b      -  asks you which browsr you want to change the current one with
>
> autoplay, ap    -  changes the autoplay for video playists
>
> display, d      -  displays the current settings for xgem
>
> exit, e         -  exits the settings without saving anything
>
> playlist, p     -  changes whether playlist mode should default to video playlists or audio playlists
>                    to eliminate the need of calling the video or audio argument for playlist
>
> custom-bp, cbp  -  changes the path so you can run any browser you want(You will need to setup your browser setting as "custom" for this to work),`)
				
			case "save", "s":
				fmt.Printf(`> xgem: here is what will be saved:
> Browser: %s
> Autoplay: %t
> Playlist Mode: %s
> Custom Browser Path: %s
`, newConfigs.UserBrowser, newConfigs.Autoplay, newConfigs.PlaylistMode, newConfigs.CustomBrowserPath)
				fmt.Println("> xgem: Are you done editing?[y/n]")
				option, err := player.GetInput(reader, "> ")
				if err != nil {
					return err
				}

				if strings.ToLower(option[0]) == "y" || strings.ToLower(option[0]) == "yes" {
					if err := configs.Write(jsonPath, newConfigs); err != nil {
						return err
					}
					fmt.Println("> xgem: All set! Goodbye and enjoy the show!")
					break configCli
				}
				
			case "browser", "b":
				fmt.Println("> xgem: Which browser would you like to use for video rendering?")
				newBrowser, err := player.GetInput(reader, "> ")
				if err != nil {
					return err
				}

				newConfigs.UserBrowser = newBrowser[0]

			case "autoplay", "ap":
				if currentConfigs.Autoplay {
					fmt.Println("> xgem: Default autoplay is currently turned on")
					fmt.Println("> xgem: would you like to turn it off?[y/n]")

					option, err := player.GetInput(reader, "> ")
					if err != nil {
						return err
					}

					if strings.ToLower(option[0]) == "y" || strings.ToLower(option[0]) == "yes" {
						newConfigs.Autoplay = false
					}

				} else {
					fmt.Println("> xgem: Default autoplay is currently turned off")
					fmt.Println("> xgem: would you like to turn it on?[y/n]")

					option, err := player.GetInput(reader, "> ")
					if err != nil {
						return err
					}

					if strings.ToLower(option[0]) == "y" || strings.ToLower(option[0]) == "yes" {
						newConfigs.Autoplay = true
					}
				}

			case "playlist", "p":
				fmt.Printf(`> xgem: Playlists currently default to %s, what would you like it to change to?
> Options to type in ["audio", "video"]
`, currentConfigs.PlaylistMode)

				newPlaylistMode, err := player.GetInput(reader, "> ")
				if err != nil {
					return err
				}

				if newPlaylistMode[0] != "audio" && newPlaylistMode[0] != "video" {
					fmt.Printf("> xgem: Warning: %s is not a valid playlist mode, playlist will not work properly.\n", newPlaylistMode[0])
				} 

				newConfigs.PlaylistMode = newPlaylistMode[0]

			case "custom-bp", "cbp":
				fmt.Println("> xgem: Type in the path to the executable binaries of the browser you'd want to use.")
				newCustomBrowserPath, err := player.GetInput(reader, "> ")
				if err != nil {
					return err
				}
	
				newConfigs.CustomBrowserPath = newCustomBrowserPath[0]
				fmt.Println("> xgem: If you want to use this feature, set your browser into \"custom\" for it to work.")
				
			case "display", "d":
				fmt.Printf(`> xgem: Here are your current user settings:
> Browser: %s
> Autoplay: %t
> Playlist Mode: %s
> Custom Browser Path: %s
`, currentConfigs.UserBrowser, currentConfigs.Autoplay, currentConfigs.PlaylistMode, currentConfigs.CustomBrowserPath)
				
			case "exit", "e":
				break configCli

			default:
				fmt.Println("> xgem: Unknown command.")
			}
		}
	}

	return nil
}