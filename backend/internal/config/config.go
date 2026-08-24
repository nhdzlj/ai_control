package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	Redis     RedisConfig     `yaml:"redis"`
	MQTT      MQTTConfig      `yaml:"mqtt"`
	Algorithm AlgorithmConfig `yaml:"algorithm"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Dbname   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type MQTTConfig struct {
	Broker   string `yaml:"broker"`
	ClientID string `yaml:"client_id"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	TopicSub string `yaml:"topic_sub"`
}

type AlgorithmConfig struct {
	GlanceMaxSeconds     int `yaml:"glance_max_seconds"`
	PeeMaxSeconds        int `yaml:"pee_max_seconds"`
	AlertTimeoutSeconds  int `yaml:"alert_timeout_seconds"`
	DebounceLeaveSeconds int `yaml:"debounce_leave_seconds"`
	DebounceEnterSeconds int `yaml:"debounce_enter_seconds"`
}

var GlobalConfig *Config

func LoadConfig(path string) (*Config, error) {
	if path == "" {
		path = "config.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("[Config] Warning: Failed to read config file at %s, using defaults: %v", path, err)
		cfg := GetDefaultConfig()
		GlobalConfig = cfg
		return cfg, nil
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	GlobalConfig = &cfg
	return &cfg, nil
}

func GetDefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: 8080,
			Mode: "debug",
		},
		Database: DatabaseConfig{
			Host:     "127.0.0.1",
			Port:     5432,
			User:     "iot_user",
			Password: "iot_password_123",
			Dbname:   "iot_hub",
			SSLMode:  "disable",
		},
		Redis: RedisConfig{
			Host:     "127.0.0.1",
			Port:     6379,
			Password: "iot_redis_123",
			DB:       0,
		},
		MQTT: MQTTConfig{
			Broker:   "tcp://127.0.0.1:1883",
			ClientID: "iot_backend_server",
			TopicSub: "iot/+/+/up/#",
		},
		Algorithm: AlgorithmConfig{
			GlanceMaxSeconds:     15,
			PeeMaxSeconds:        150,
			AlertTimeoutSeconds:  1800,
			DebounceLeaveSeconds: 5,
			DebounceEnterSeconds: 3,
		},
	}
}
