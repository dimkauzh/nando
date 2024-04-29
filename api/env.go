package nando

import (
	"github.com/joho/godotenv"
	"os"
)

func LoadFromEnv(VarName string) (string, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return "", err
	}

	return os.Getenv(VarName), nil
}
