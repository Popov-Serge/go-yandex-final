package config

import "os"

const (
	defaultPort   = "7540"
	defaultDBFile = "scheduler.db"
)

type Config struct {
	Port   string
	DBFile string
}

func Load() Config {
	cfg := Config{
		Port:   defaultPort,
		DBFile: defaultDBFile,
	}
	if v := os.Getenv("TODO_PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("TODO_DBFILE"); v != "" {
		cfg.DBFile = v
	}
	return cfg
}
