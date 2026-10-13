package main

import (
	"fmt"
	"github.com/xylecara/xgem/audioutil"
	"github.com/xylecara/xgem/player"
	"log"
	"os"

	"github.com/gopxl/beep"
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

	streamer, format, err = audioutil.AudioDecoder(soundFile)
	if err != nil {
		log.Fatal(err)
	}
	defer streamer.Close()

	err = player.AudioPlayer(streamer, format)
	if err != nil {
		log.Fatal(err)
	}
}
