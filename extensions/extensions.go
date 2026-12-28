package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/vorbis"
	"github.com/gopxl/beep/wav"
)

var (
	ErrNotSupported = errors.New("xgem: audio extension is not supported")
	ErrNoMediaFiles = errors.New("xgem: no supported media files detected in this directory")
)

func FormatDecoder(ext string, soundFile *os.File) (beep.StreamSeekCloser, beep.Format, error) {
	var streamer beep.StreamSeekCloser
	var format beep.Format
	var err error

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

	case ".mp4", ".webm":
		// Video stuff go here
		return nil, beep.Format{}, nil

	default:
		return nil, beep.Format{}, ErrNotSupported
	}

	return streamer, format, nil
}

func DirectoryReader(directory, mediaTarget string) ([]string, error) {
	var mediaFiles []string

	workDir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	files, err := os.ReadDir(filepath.Join(workDir, directory))
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if strings.ToLower(mediaTarget) == "audio" {
			switch filepath.Ext(file.Name()) {
			case ".wav", ".ogg", ".mp3", ".flac":
				mediaFiles = append(mediaFiles, filepath.Join(workDir, directory, file.Name()))
			default:
				continue
			}
		} else if strings.ToLower(mediaTarget) == "video" {
			switch filepath.Ext(file.Name()) {
			case ".mp4", ".webm":
				mediaFiles = append(mediaFiles, filepath.Join(workDir, directory, file.Name()))

			default:
				continue

			}
		}
	}

	if len(mediaFiles) <= 0 {
		return nil, ErrNoMediaFiles
	}

	return mediaFiles, nil
}
