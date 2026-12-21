package main

import (
	"log"

	"github.com/Popov-Serge/go-yandex-final/internal/config"
	"github.com/Popov-Serge/go-yandex-final/internal/server"
)

func main() {
	if err := server.Run(config.Load()); err != nil {
		log.Fatal(err)
	}
}
