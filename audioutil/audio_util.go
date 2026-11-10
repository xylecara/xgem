package audioutil

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/vorbis"
	"github.com/gopxl/beep/wav"
)

var ErrNotSupported = errors.New("audioutil: audio extension is not supported")

func AudioDecoder(soundFile *os.File, multiAudioMode bool, filename string) (beep.StreamSeekCloser, beep.Format, error){
	var streamer beep.StreamSeekCloser
	var format beep.Format
	var err error
	var ext string

	if !multiAudioMode {
		ext = filepath.Ext(os.Args[1])
	} else {
		ext = filepath.Ext(filename)
	}
	
	switch ext {
	case ".wav":
		streamer, format, err = wav.Decode(soundFile)
		if err != nil {
			return nil, beep.Format{}, err
		}

	case ".mp3":
		streamer, format, err = mp3.Decode(soundFile)
		if err != nil {
			return nil, beep.Format{}, err
		}

	case ".ogg":
		streamer, format, err = vorbis.Decode(soundFile)
		if err != nil {
			return nil, beep.Format{}, err
		}

	case ".flac":
		streamer, format, err = flac.Decode(soundFile)
		if err != nil {
			return nil, beep.Format{}, err
		}

	default:
		return nil, beep.Format{}, ErrNotSupported
	}
	
	return streamer, format, nil
}