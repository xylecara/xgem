package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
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

	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	path := dir + "/" + os.Args[1]
	soundFile, err := os.Open(path)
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

	ctrl := &beep.Ctrl{Streamer: beep.Loop(1, streamer), Paused: false}

	done := make(chan bool)
	speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
		done <- true
	})))

	var commands string
	fmt.Println("enter \"exit\" to exit program, \"replay\" to replay a song, \"pause\" to pause a song, \"play\" to unpause a song.")

player:
	for {
		fmt.Print("> ")
		fmt.Scanln(&commands)

		switch strings.ToLower(commands) {
		case "exit":
			break player

		case "replay":
			select {
			case <-done:
				done = make(chan bool)
				speaker.Lock()
				err := streamer.Seek(0)
				if err != nil {
					log.Fatal(err)
				}
				speaker.Unlock()

				speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
					done <- true
				})))

			default:
				fmt.Println("> xgem: A song is still playing")
			}
		
		case "pause":
			if !ctrl.Paused {
				speaker.Lock()
				ctrl.Paused = true
				speaker.Unlock()
			} else {
				fmt.Println("> xgem: The song is already paused")
			}

		case "play":
			if ctrl.Paused {
				speaker.Lock()
				ctrl.Paused = false
				speaker.Unlock()
			} else {
				fmt.Println("> xgem: The song is already playing")
			}

		default:
			fmt.Println("> xgem: Unknown command")
		}
	}
}
