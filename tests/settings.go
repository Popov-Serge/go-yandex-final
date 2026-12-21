package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true
var Search = true

// Token генерируется при запуске тестов, поэтому всегда актуален.
// Пароль берётся из TODO_PASSWORD, по умолчанию — 12345 (как в .env).
var Token string

func init() {
	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		password = "12345"
	}
	Token = generateToken(password)
}

func generateToken(password string) string {
	sum := sha256.Sum256([]byte(password))
	claims := jwt.MapClaims{
		"hash": hex.EncodeToString(sum[:]),
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(password))
	if err != nil {
		panic(err)
	}
	return token
}
