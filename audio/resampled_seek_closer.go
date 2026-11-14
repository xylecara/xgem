package audio

import "github.com/gopxl/beep"

type ResampledSeekCloser struct {
	streamer   beep.Streamer
	seeker     beep.StreamSeekCloser
	closer     beep.StreamSeekCloser
	quality    int

	sourceRate beep.SampleRate
	targetRate beep.SampleRate
	position   int
}

// Takes in quality integer, format from the audio, Rate of what will be changed, and streamer of the decoded audio
// format will be used for sourceRate and resampling.
func NewResampledSeekCloser(quality int, originalFormat beep.Format, targetRate beep.SampleRate, s beep.StreamSeekCloser) *ResampledSeekCloser {
	return &ResampledSeekCloser{
		streamer:   beep.Resample(quality, originalFormat.SampleRate, targetRate, s),
		seeker:     s,
		closer:     s,
		quality:    quality,
		sourceRate: originalFormat.SampleRate,
		targetRate: targetRate,
	}
}

//r.position += n to ensure the position tracker stays synchronized with audio playback
func (r *ResampledSeekCloser) Stream(samples [][2]float64) (n int, ok bool) {
	n, ok = r.streamer.Stream(samples)
	r.position += n
	return n, ok
}

func (r *ResampledSeekCloser) Err() error {
	return r.seeker.Err()
}

func (r *ResampledSeekCloser) Len() int {
	return int(float64(r.seeker.Len()) * float64(r.targetRate) / float64(r.sourceRate))
}

func (r *ResampledSeekCloser) Position() int {
	return r.position
}
 
func (r *ResampledSeekCloser) Seek(p int) error {
	if p < 0 {
		p = 0
	} else if p > r.Len() {
		p = r.Len()
	}

	// Simplified formula: p * r.sourceRate / r.targetRate
	sourcePos := int(float64(p) * float64(r.sourceRate) / float64(r.targetRate))
	if err := r.seeker.Seek(sourcePos); err != nil {
		return err
	}

	r.streamer = beep.Resample(r.quality, r.sourceRate, r.targetRate, r.seeker)
	r.position = p
	return nil
}

func (r *ResampledSeekCloser) Close() error {
	return r.closer.Close()
}
