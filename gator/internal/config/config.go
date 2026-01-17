package config

import (
	"encoding/json"
	"log"
	"os"
	"path"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() *Config {
	fileContent, err := os.ReadFile(configFilePath())
	if err != nil {
		log.Fatalf("configuration file not found: %s", configFileName)
	}

	var cfg Config
	if err := json.Unmarshal(fileContent, &cfg); err != nil {
		log.Fatal("invalid json in configuration file")
	}

	return &cfg
}

func (cfg *Config) SetUser(username string) {
	cfg.CurrentUserName = username
	if err := write(cfg); err != nil {
		log.Fatalf("error setting user in %s: %v", configFileName, err)
	}

	log.Printf("successfully logged in as %s", username)
}

func write(cfg *Config) error {
	fileContent, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(configFilePath(), fileContent, os.ModeExclusive); err != nil {
		return err
	}

	return nil
}

func configFilePath() string {
	homedir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("could not determine home path: %v", err)
	}

	configPath := path.Join(homedir, configFileName)

	return configPath
}
