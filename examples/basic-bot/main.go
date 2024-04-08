package main

import (
	"log"

	"github.com/vuelto-org/nando/api"
)


func main() {
	tk, err := nando.LoadFromEnv("token")
  if err != nil {
    panic(err)
  }

  gd, err := nando.LoadFromEnv("guildid")
  if err != nil {
    panic(err)
  }

	client, err := nando.NewNandoClient(tk, gd)
	if err != nil {
		log.Fatalf("Error creating new Client: %s", err)
	}

  client.Connect()

	// Optional, added this for fun
	client.BotRunningMessage = "yay :)"
  client.BotConnectingMessage = "cmon :|"
	client.BotClosingMessage = "awww :("

	client.HandleQuit()
}
