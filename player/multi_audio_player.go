package player

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/xylecara/xgem/audioutil"
)

type Queue struct {
	streamers []beep.Streamer
}

func (q *Queue) Add(streamers ...beep.Streamer) {
	q.streamers = append(q.streamers, streamers...)
}

func (q *Queue) Stream(samples [][2]float64) (n int, ok bool) {
	filled := 0
	for filled < len(samples) {
		if len(q.streamers) == 0 {
			for i := range samples[filled:] {
				samples[i][0] = 0
				samples[i][1] = 0
			}
			break
		}
		n, ok := q.streamers[0].Stream(samples[filled:])
		if !ok {
			q.streamers = q.streamers[1:]
		}

		filled += n
	}

	return len(samples), true
}

func (q *Queue) Err() error {
	return nil
}

func MultiTrackAudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	var queue Queue
	sampleRate := beep.SampleRate(48000)

	fmt.Println("Initializing playlist mode. Type in a song in the current folder to add in the playlist")
	speaker.Init(sampleRate, sampleRate.N(time.Second/10))
	for {
		var input string
		fmt.Print("> ")
		fmt.Scan(&input)

		if strings.ToLower(input) == "exit" {
			break
		} else {
			songFile, err := os.Open(input)
			if err != nil {
				return err
			}

			streamer, format, err := audioutil.AudioDecoder(songFile, true, input)
			if err != nil {
				return err
			}

			resampled := beep.Resample(4, format.SampleRate, sampleRate, streamer)

			speaker.Lock()
			queue.Add(resampled)
			speaker.Unlock()
		}
	}

	fmt.Println("xgem is now playing a playlist. Incase you are lost, type \"help\"")

	done := make(chan bool)
	speaker.Play(beep.Seq(&queue, beep.Callback(func() {
		done <- true
	})))

	<-done
	return nil
}
