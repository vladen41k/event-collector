package config

import (
	"log"
	"time"

	arg "github.com/alexflint/go-arg"
)

type Config struct {
	Env     string `arg:"env:ENV" default:"dev"`
	AppName string `arg:"env:APP_NAME" default:"event-collector"`

	HTTPServer
	KafkaProducer
	GRPCClient
}

type HTTPServer struct {
	Address     string        `arg:"required,env:HTTP_ADDRESS"`
	Timeout     time.Duration `arg:"env:HTTP_TIMEOUT" default:"5s"`
	IdleTimeout time.Duration `arg:"env:HTTP_IDLE_TIMEOUT" default:"60s"`
}

type KafkaProducer struct {
	Topic   string `arg:"required,env:KAFKA_TOPIC"`
	Address string `arg:"required,env:KAFKA_ADDRESS"`
}

type GRPCClient struct {
	Address string        `arg:"required,env:GRPC_ADDRESS"`
	Timeout time.Duration `arg:"env:GRPC_TIMEOUT" default:"3s"`
}

func MustLoad() *Config {
	var cfg Config
	if err := arg.Parse(&cfg); err != nil {
		log.Fatalf("arg.Parse: %s", err)
	}

	return &cfg
}
