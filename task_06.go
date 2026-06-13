package main

import "os"

type Config struct {
	Username string
	Password string
}

func LoadConfig() Config {
	return Config{
		Username: os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
	}
}

func main() {}
