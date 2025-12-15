package config

import (
	"encoding/json"
	"os"
)

// Config 配置結構
type Config struct {
	ServerIP      string `json:"server_ip"`
	ServerPort    string `json:"server_port"`
	EncryptionKey string `json:"encryption_key"`
}

// Load 讀取配置檔案
func Load(filename string) (*Config, error) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = json.Unmarshal(file, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
