package player

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/xylecara/xgem/audio"
)

type Track struct {
	streamer beep.StreamSeekCloser
	format   beep.Format
	title    string
}

type Queue struct {
	tracks       []Track
	currentTrack int
}

func (q *Queue) Add(Track Track) {
	q.tracks = append(q.tracks, Track)
}

func (q *Queue) JumpToTrack(targetTrack int) {
	if targetTrack < len(q.tracks) && targetTrack >= 0 {
		q.currentTrack = targetTrack
	} else {
		fmt.Printf("Pick a number between %v and %v \n", 1, len(q.tracks))
	}
}

func (q *Queue) Stream(samples [][2]float64) (n int, ok bool) {
	filled := 0
	for filled < len(samples) {
		//Play silence if there are no more tracks to be found
		if q.currentTrack >= len(q.tracks) {
			for i := range samples[filled:] {
				samples[i][0] = 0
				samples[i][1] = 0
			}
			break
		}

		n, ok := q.tracks[q.currentTrack].streamer.Stream(samples[filled:])

		//Moves to the track next in line instead of deleting the last track for replayability
		if !ok {
			q.currentTrack++
		}

		filled += n
	}

	return len(samples), true
}

func (q *Queue) Err() error {
	return nil
}

func MultiTrackAudioPlayer(streamer beep.StreamSeekCloser, format beep.Format) error {
	queue := &Queue{}
	reader := bufio.NewReader(os.Stdin)
	targetSampleRate := beep.SampleRate(48000)

	fmt.Println("Initializing playlist mode. Type in a song in the current folder to add in the playlist")
	speaker.Init(targetSampleRate, targetSampleRate.N(time.Second/10))

initialize:
	for {
		var input string
		fmt.Print("> ")
		fmt.Scan(&input)

		switch strings.ToLower(input) {
		case "exit":
			os.Exit(0)
		case "done":
			break initialize
		default:
			songFile, err := os.Open(input)
			if err != nil {
				return err
			}

			streamer, format, err := audio.MultiTrackDecoder(songFile, input)
			if err != nil {
				return err
			}

			resampled := audio.NewResampledSeekCloser(4, format, targetSampleRate, streamer)

			speaker.Lock()
			queue.Add(
				Track{
					streamer: resampled,
					format:   beep.Format{SampleRate: targetSampleRate, NumChannels: format.NumChannels, Precision: format.Precision},
					title:    input,
				},
			)
			speaker.Unlock()
		}
	}

	fmt.Println("xgem is now playing a playlist. Incase you are lost, type \"help\"")
	ctrl := &beep.Ctrl{Streamer: beep.Loop(1, queue.tracks[queue.currentTrack].streamer), Paused: false}

	done := make(chan bool)
	speaker.Play(beep.Seq(queue.tracks[queue.currentTrack].streamer, beep.Callback(func() {
		done <- true
	})))

	player := &AudioPlayer{
		songFinished: false,
		done:         done,

		reader:   reader,
		ctrl:     ctrl,
		streamer: queue.tracks[queue.currentTrack].streamer,
		format:   queue.tracks[queue.currentTrack].format,
	}

	err := player.AudioControls()
	if err != nil {
		return err
	}

	return nil
}
