package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Reddis                  DatabaseConfig          `yaml:"database"`
	Kafka                   KafkaConfig             `yaml:"kafka"`
	Redis                   RedisConfig             `yaml:"redis"`
	LinkServiceSettings     LinkServiceSettings     `yaml:"LinkServiceSettings"`
	RedirectServiceSettings RedirectServiceSettings `yaml:"RedirectServiceSettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type KafkaConfig struct {
	Host                 string `yaml:"host"`
	Port                 int    `yaml:"port"`
	LinkEventsTopicName  string `yaml:"link_events_topic_name"`
	ClickEventsTopicName string `yaml:"click_events_topic_name"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type LinkServiceSettings struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type RedirectServiceSettings struct {
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}
