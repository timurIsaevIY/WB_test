package config

import (
	"github.com/caarlos0/env/v11"
	"log"
	"os"
	"time"
)

type Config struct {
	DB      Database   `envPrefix:"DB_"`
	HttpSrv HttpServer `envPrefix:"HTTP_"`
	Kafka   Kafka      `envPrefix:"KAFKA_"`
}

type Database struct {
	Name string `env:"NAME" envDefault:"orders"`
	Host string `env:"HOST" envDefault:"postgres"`
	Port string `env:"PORT" envDefault:"5432"`
	User string `env:"USER" envDefault:"user"`
	Pass string `env:"PASS" envDefault:"user"`
}

type HttpServer struct {
	Address      string        `env:"ADDRESS" envDefault:"8080"`
	IdleTimeout  time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
}

type Kafka struct {
	Address string `env:"ADDRESS" envDefault:"kafka:9092"`
	Topic   string `env:"TOPIC" envDefault:"orders"`
}

func Load() Config {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("Failed to parse config: %v", err)
		os.Exit(1)
	}
	return cfg
}
