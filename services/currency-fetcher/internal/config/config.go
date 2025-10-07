package config

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env       string    `yaml:"env" env-default:"local" env-required:"true"`
	Kafka     Kafka     `yaml:"kafka" env-required:"true"`
	ClientAPI ClientAPI `yaml:"provider" env-required:"true"`
}

type Kafka struct {
	Address []string `yaml:"address" env-required:"true"`
	Topics  Topics   `yaml:"topics" env-required:"true"`
}

type Topics struct {
	CryptoTickerRaw string `yaml:"crypto_ticker_raw" env-required:"true"`
	CryptoErrors    string `yaml:"crypto_errors" env-required:"true"`
}

type ClientAPI struct {
	ApiKey  string        `yaml:"apiKey" env:"PROVIDER_API_KEY"`
	BaseUrl string        `yaml:"baseUrl" env-required:"true"`
	Period  time.Duration `yaml:"period" env-required:"true"`
}

func LoadConfig() *Config {
	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		configPath = "./configs/config.yaml"
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("CONFIG_PATH %s does not exist", configPath)
	}

	var config Config

	if err := cleanenv.ReadConfig(configPath, &config); err != nil {
		log.Fatalf("Error reading config: %s", err)
	}

	if err := cleanenv.ReadEnv(&config); err != nil {
		log.Fatalf("Error reading env: %s", err)
	}
	if path := os.Getenv("PROVIDER_API_KEY_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("failed to read PROVIDER_API_KEY_FILE: %v", err)
		}
		config.ClientAPI.ApiKey = strings.TrimSpace(string(data))
	}
	if config.ClientAPI.ApiKey == "" {
		log.Fatalf("missing PROVIDER_API_KEY")
	}

	return &config
}
