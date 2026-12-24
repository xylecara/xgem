package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xylecara/xgem/configs"
	"github.com/xylecara/xgem/player"
)

func Settings(home string) error {
	reader := bufio.NewReader(os.Stdin)
	jsonPath := filepath.Join(home, ".xgem", "configs.json")

	currentConfigs, err := configs.Read(jsonPath)
	if err != nil {
		return err
	}
	
	newConfigs := &configs.Configs{
		UserBrowser: currentConfigs.UserBrowser,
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
> help, h       -  shows all the available cmmands
> save, s       -  saves whatever you have changed in the setttings
> browser, b    -  asks you which browsr you want to change the current one with
> autoplay, ap  -  changes the autoplay for video playists
> display, d    -  displays the current settings for xgem
> exit, e       -  exits the settings without saving anything`)
				
			case "save", "s":
				fmt.Printf(`> xgem: here is what will be saved:
> Browser: %s
> Autoplay: %t
`, newConfigs.UserBrowser, newConfigs.Autoplay)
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
				
			case "display", "d":
				fmt.Printf(`> xgem: Here are your current user settings:
> Browser: %s
> Autoplay: %t
`, currentConfigs.UserBrowser, currentConfigs.Autoplay)
				
			case "exit", "e":
				break configCli

			default:
				fmt.Println("> xgem: Unknown command.")
			}
		}
	}

	return nil
}