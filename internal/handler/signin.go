package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

type signInRequest struct {
	Password string `json:"password"`
}

type signInResponse struct {
	Token string `json:"token"`
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	var req signInRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, err.Error())
		return
	}

	password := os.Getenv("TODO_PASSWORD")
	if req.Password != password {
		writeError(w, "Неверный пароль")
		return
	}

	token, err := generateToken(password)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, signInResponse{Token: token})
}
