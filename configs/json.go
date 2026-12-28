package configs

import (
	"encoding/json"
	"os"
)

type Configs struct {
	UserBrowser       string `json:"userBrowser"`
	Autoplay          bool   `json:"autoplay"`
	PlaylistMode      string `json:"playlistMode"`
	CustomBrowserPath string `json:"customBrowserPath"`
}

func Read(jsonFilePath string) (Configs, error) {
	file, err := os.Open(jsonFilePath)
	if err != nil {
		return Configs{}, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	configs := Configs{}
	if err := decoder.Decode(&configs); err != nil {
		return Configs{}, err
	}

	return configs, nil
}

func Write(jsonFilePath string, configs *Configs) error {
	file, err := os.Create(jsonFilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "\t")
	if err := encoder.Encode(&configs); err != nil {
		return nil
	}

	return nil
}
