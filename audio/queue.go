package audio

import (
	"fmt"
	"strconv"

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

func (q *Queue) TitleSorter() {
	counts := make(map[string]int)

	for i, track := range q.Tracks {
		counts[track.Title]++
		if counts[track.Title] > 1{
			q.Tracks[i].Title = track.Title + "(" + strconv.Itoa(counts[track.Title]) + ")"
		}
	}
}

func (q *Queue) JumpToTrack(TargetTrack int) error {
	if TargetTrack < len(q.Tracks) && TargetTrack >= 0 {
		q.CurrentTrack = TargetTrack
		err := q.Tracks[q.CurrentTrack].Streamer.Seek(0)
		if err != nil {
			return err
		}
	} else {
		fmt.Printf("Pick a number between %v and %v \n", 1, len(q.Tracks))
	}

	return nil
}

func (q *Queue) Reset() {
	q.CurrentTrack = 0
	for _, t := range q.Tracks {
		t.Streamer.Seek(0)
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
			if filled == 0 {
				return 0, false
			}

			break
		}

		n, ok := q.Tracks[q.CurrentTrack].Streamer.Stream(samples[filled:])

		//Moves to the track next in line instead of deleting the last track for replayability
		if !ok {
			q.CurrentTrack++
			continue
		}

		filled += n
	}

	return filled, true
}

func (q *Queue) Err() error {
	return nil
}
