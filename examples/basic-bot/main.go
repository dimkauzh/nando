package main

import (
	"log"
	"os"
  "strings"

	"github.com/joho/godotenv"
	"github.com/vuelto-org/nando/api"
)

func LoadToken() string {
  err := godotenv.Load(".env")
  if err != nil{
    log.Fatalf("Error loading .env file: %s", err)
  }

  return os.Getenv("token")
}

func main() {
  tk := LoadToken()
  client, err := nando.NewNandoClient(tk)
  if err != nil {
    log.Fatalf("Error creating new Client: %s", err)
  }
  
  // Optional, added this for fun
  client.BotRunningMessage = "yay :)"
  client.BotClosingMessage = "awww :("

  client.HandleQuit()
}

