package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env       string        `yaml:"env" env-default:"local" env-required:"true"`
	Kafka     Kafka         `yaml:"kafka" env-required:"true"`
	ClientAPI ClientAPI     `yaml:"provider" env-required:"true"`
	Period    time.Duration `yaml:"period" env-required:"true"`
}

type Kafka struct {
	Address       []string      `yaml:"address" env-required:"true"`
	Topics        Topics        `yaml:"topics" env-required:"true"`
	ConsumerGroup ConsumerGroup `yaml:"consumer_group" env-required:"false"`
}

type Topics struct {
	CryptoTickerRaw string `yaml:"crypto_ticker_raw" env-required:"true"`
	CryptoErrors    string `yaml:"crypto_errors" env-required:"true"`
}

type ConsumerGroup struct {
	Storage string `yaml:"storage" env-required:"true"`
}

type ClientAPI struct {
	ApiKey  string `yaml:"apiKey" env:"PROVIDER_API_KEY"`
	BaseUrl string `yaml:"baseUrl" env-required:"true"`
}

type Postgres struct {
	Host     string `env:"POSTGRES_HOST" env-required:"true"`
	Port     string `env:"POSTGRES_PORT" env-required:"true"`
	Database string `env:"POSTGRES_DB" env-required:"true"`
	User     string `env:"POSTGRES_USER" env-required:"true"`
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
}

type FullConfig struct {
	Config
	Postgres Postgres
}

func LoadConfig() *FullConfig {
	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		configPath = "./configs/config.yaml"
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("CONFIG_PATH %s does not exist", configPath)
	}

	var fullConfig FullConfig

	// Загружаем основную конфигурацию из YAML
	if err := cleanenv.ReadConfig(configPath, &fullConfig.Config); err != nil {
		log.Fatalf("Error reading config: %s", err)
	}

	// Загружаем Postgres конфигурацию из env переменных
	if err := cleanenv.ReadEnv(&fullConfig.Postgres); err != nil {
		log.Fatalf("Error reading postgres env: %s", err)
	}

	// Загрузка API ключа из файла если нужно
	if path := os.Getenv("PROVIDER_API_KEY_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("failed to read PROVIDER_API_KEY_FILE: %v", err)
		}
		fullConfig.ClientAPI.ApiKey = strings.TrimSpace(string(data))
	}

	// Загрузка пароля PostgreSQL из файла если нужно
	if path := os.Getenv("POSTGRES_PASSWORD_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("failed to read POSTGRES_PASSWORD_FILE: %v", err)
		}
		fullConfig.Postgres.Password = strings.TrimSpace(string(data))
	}

	return &fullConfig
}
