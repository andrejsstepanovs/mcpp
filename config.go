package mcpp

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Servers map[string]ServerConfig `json:"servers"`
}

type ServerConfig struct {
	Transport   string            `json:"transport"`
	URL         string            `json:"url,omitempty"`
	Description string            `json:"description,omitempty"`
	Command     string            `json:"command"`
	Args        []string          `json:"args,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
}

// returns (Config, file error, marshal error)
func LoadConfigFromFile(path string) (Config, error, error) {
	var config Config

	fileContents, err := getFileContents(path)
	if err != nil {
		return Config{}, err, nil
	}

	err = json.Unmarshal([]byte(fileContents), &config)
	if err != nil {
		return Config{}, err, nil
	}

	for name := range config.Servers {
		if strings.Contains(name, "-") {
			return Config{}, nil, fmt.Errorf("invalid server name %q: cannot contain '-'", name)
		}
	}

	return config, nil, nil
}

func getFileContents(filename string) (string, error) {
	file, err := os.ReadFile(filename) // nolint:gosec
	if err != nil {
		return "", fmt.Errorf("failed to read file %q err: %v", filename, err)
	}
	return string(file), nil
}
