package handler

import (
	_ "embed"
	"log"
	"net/http"
)

//go:embed openapi.yaml
var openAPISpec []byte

//go:embed redoc.html
var redocHTML []byte

func docsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	if _, err := w.Write(redocHTML); err != nil {
		log.Printf("docsHandler: %v", err)
	}
}

func docsRedirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/api/docs", http.StatusPermanentRedirect)
}

func openAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=UTF-8")
	if _, err := w.Write(openAPISpec); err != nil {
		log.Printf("openAPIHandler: %v", err)
	}
}
