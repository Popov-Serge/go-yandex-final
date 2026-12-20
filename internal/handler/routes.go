package handler

import "net/http"

func RegisterRoutesOn(mux *http.ServeMux) {
	mux.HandleFunc("/api/docs", docsHandler)
	mux.HandleFunc("/api/docs/", docsHandler)
	mux.HandleFunc("/docs", docsRedirectHandler)
	mux.HandleFunc("/api/openapi.yaml", openAPIHandler)
	mux.HandleFunc("/api/nextdate", nextDateHandler)
	mux.HandleFunc("/api/signin", signInHandler)
	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("/api/tasks", auth(tasksHandler))
	mux.HandleFunc("/api/task/done", auth(doneHandler))
}
