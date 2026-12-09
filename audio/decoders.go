package audio

import (
	"os"
	"path/filepath"

	"github.com/gopxl/beep"
	"github.com/xylecara/xgem/extensions"
)

func Decoder(soundFile *os.File, ext string) (beep.StreamSeekCloser, beep.Format, error) {
	streamer, format, err := extensions.FormatDecoder(filepath.Ext(ext), soundFile)
	if err != nil {
		return nil, beep.Format{}, err
	}

	return streamer, format, nil
}
