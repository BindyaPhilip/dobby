package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type ServerConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type AppConfig struct {
	Env string `yaml:"env"`
}

type Config struct {
	Server ServerConfig `yaml:"server"`
	App    AppConfig    `yaml:"app"`
}

var defaultConfig = Config{
	Server: ServerConfig{
		Host: "0.0.0.0",
		Port: "8080",
	},
	App: AppConfig{
		Env: "development",
	},
}

func Load(str []byte) (*Config, error) {
	cfg := defaultConfig
	if err := yaml.UnmarshalStrict(str, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func LoadFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return Load(data)
}

