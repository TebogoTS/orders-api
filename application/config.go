package application

import (
	"os"
	"strconv"
)

type Config struct {
	RedisAddress string
	ServerPort   uint16
}

func LoadConfig() Config {
	cfg := Config{
		RedisAddress: "localhost:6379",
		ServerPort:   3000,
	}

	if redisAddr, exits := os.LookupEnv("REDIS_ADDRESS"); exits {
		cfg.RedisAddress = redisAddr
	}

	if serverPort, exits := os.LookupEnv("SERVER_PORT"); exits {
		if port, err := strconv.ParseUint(serverPort, 10, 16); err == nil {
			cfg.ServerPort = uint16(port)
		}
	}
	return cfg
}
