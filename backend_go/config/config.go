package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var JwtSecret []byte


func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println(" .env file not found, using system env ")
	}

	JwtSecret = []byte(os.Getenv("JWT_SECRET"))

	if len(JwtSecret) == 0 {
		log.Fatal("JWT_SECRET not found in .env")
	}
}

// helper function
func GetEnv(key string) string {
	return os.Getenv(key)
}