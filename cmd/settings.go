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

	newConfigs := &configs.Configs{}

configCli:
	for {
		fmt.Println("What would you like to change?")
		command, err := player.GetInput(reader, "> ")
		if err != nil {
			return err
		}

		if len(command) < 1 {
			fmt.Println("> xgem: Empty command! Try typing \"help\" or \"h\" to learn about commands.")
		} else {
			switch strings.ToLower(command[0]) {
			case "save", "s":
				if err := configs.Write(jsonPath, newConfigs); err != nil {
					return err
				}

				fmt.Println("> xgem: Are you done editing?[y/n]")
				option, err := player.GetInput(reader, "> ")
				if err != nil {
					return err
				}

				if strings.ToLower(option[0]) == "y" || strings.ToLower(option[0]) == "yes" {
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

			case "exit", "e":
				break configCli

			default:
				fmt.Println("> xgem: Unknown command.")
			}
		}
	}

	return nil
}