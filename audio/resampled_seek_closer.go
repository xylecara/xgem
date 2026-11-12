package audio

import "github.com/gopxl/beep"

type ResampledSeekCloser struct {
	streamer beep.Streamer
	seeker beep.StreamSeekCloser
	closer beep.StreamSeekCloser
	format beep.Format
}

func NewResampledSeekCloser(quality int, originalFormat beep.Format, targetRate beep.SampleRate, s beep.StreamSeekCloser) *ResampledSeekCloser {
	resampled := beep.Resample(quality, originalFormat.SampleRate, targetRate, s)

	targetFormat := originalFormat
	targetFormat.SampleRate = targetRate

	return &ResampledSeekCloser{
		streamer: resampled,
		seeker: s,
		closer: s,
		format: targetFormat,
	}
}

func (r *ResampledSeekCloser) Stream(samples [][2]float64) (n int, ok bool) {
	return r.streamer.Stream(samples)
}

func (r *ResampledSeekCloser) Err() error {
	return r.seeker.Err()
}

func (r *ResampledSeekCloser) Len() int {
	ratio := float64(r.format.SampleRate) / float64(r.format.SampleRate)
	return int(float64(r.seeker.Len()) * ratio)
}

func (r *ResampledSeekCloser) Position() int {
	ratio := float64(r.format.SampleRate)
	return int(float64(r.seeker.Position()) * ratio)
}
    
func (r *ResampledSeekCloser) Seek(p int) error {
	ratio := float64(r.format.SampleRate)
	originalPos := int(float64(p) / ratio)
	return r.seeker.Seek(originalPos)
}

func (r *ResampledSeekCloser) Close() error {
	return r.closer.Close()
}