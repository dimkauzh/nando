package nando
import (
  "github.com/joho/godotenv"
  "os"

)
func LoadToken(YourTokenName string) (string, error) {
  err := godotenv.Load(".env")
  if err != nil{
    return "", err
  }

  return os.Getenv(YourTokenName), nil
}

