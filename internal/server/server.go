package server

import (
	"log"
	"net/http"

	"github.com/Popov-Serge/go-yandex-final/internal/config"
	"github.com/Popov-Serge/go-yandex-final/internal/handler"
	"github.com/Popov-Serge/go-yandex-final/internal/repository"
)

func Run(cfg config.Config) error {
	if err := repository.Init(cfg.DBFile); err != nil {
		return err
	}

	mux := http.NewServeMux()
	handler.RegisterRoutesOn(mux)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	addr := ":" + cfg.Port
	log.Printf("Server started on %s", addr)
	return http.ListenAndServe(addr, mux)
}
