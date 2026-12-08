package audio

import (
	"os"
	"path/filepath"

	"github.com/gopxl/beep"
	"github.com/xylecara/xgem/extensions"
)

func SingleTrackDecoder(soundFile *os.File) (beep.StreamSeekCloser, beep.Format, error) {
	ext := filepath.Ext(os.Args[1])

	streamer, format, err := extensions.FormatDecoder(ext, soundFile)
	if err != nil {
		return nil, beep.Format{}, err
	}

	return streamer, format, nil
}

func MultiTrackDecoder(soundFile *os.File, ext string) (beep.StreamSeekCloser, beep.Format, error) {
	streamer, format, err := extensions.FormatDecoder(filepath.Ext(ext), soundFile)
	if err != nil {
		return nil, beep.Format{}, err
	}

	return streamer, format, nil
}
