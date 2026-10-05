package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/wav"
)	

func main() {
	var streamer beep.StreamSeekCloser
	var format beep.Format

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments, try again.")
		return
	}

	soundFile, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	ext := filepath.Ext(os.Args[1])

	switch ext {
	case ".wav":
		streamer, format, err = wav.Decode(soundFile)
		if err != nil {
			log.Fatal(err)
		}

	case ".mp3":
		streamer, format, err = mp3.Decode(soundFile)
		if err != nil {
			log.Fatal(err)
		}

	default:
		fmt.Printf("Extension %s is not supported or recognized.\n", ext)
		return
	}
	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	speaker.Play(streamer)
	
	var commands string
	fmt.Println("enter \"exit\" to exit program")
	player:
		for {
			fmt.Print("> ")
			fmt.Scanln(&commands)

			switch commands {
			case "exit":
				break player
			default:
				fmt.Println("Unknown command")
			}
		}
}

