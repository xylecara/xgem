package audio

import (
	"fmt"

	"github.com/gopxl/beep"
)

type Track struct {
	Streamer beep.StreamSeekCloser
	Format   beep.Format
	Title    string
}

type Queue struct {
	Tracks       []Track
	CurrentTrack int
}

func (q *Queue) Add(Track Track) {
	q.Tracks = append(q.Tracks, Track)
}

func (q *Queue) JumpToTrack(TargetTrack int) {
	if TargetTrack < len(q.Tracks) && TargetTrack >= 0 {
		q.CurrentTrack = TargetTrack
	} else {
		fmt.Printf("Pick a number between %v and %v \n", 1, len(q.Tracks))
	}
}

func (q *Queue) CurrentStream() beep.StreamSeekCloser {
	if q.CurrentTrack >= 0 && q.CurrentTrack < len(q.Tracks) {
		return q.Tracks[q.CurrentTrack].Streamer
	}
	return nil
}

func (q *Queue) Stream(samples [][2]float64) (n int, ok bool) {
	filled := 0
	for filled < len(samples) {
		//Play silence if there are no more tracks to be found
		if q.CurrentTrack >= len(q.Tracks) {
			for i := range samples[filled:] {
				samples[i][0] = 0
				samples[i][1] = 0
			}
			break
		}

		n, ok := q.Tracks[q.CurrentTrack].Streamer.Stream(samples[filled:])

		//Moves to the track next in line instead of deleting the last track for replayability
		if !ok {
			q.CurrentTrack++
		}

		filled += n
	}

	return len(samples), true
}

func (q *Queue) Err() error {
	return nil
}