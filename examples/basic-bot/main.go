package main

import (
	"nando.vuelto.me/api"
)

func main() {
	tk, err := nando.LoadToken("token")
  if err != nil {
    panic(err)
  }

	client, err := nando.NewNandoClient(tk)
	if err != nil {
    panic(err)
	}

	client.BotRunningMessage = "yay :)"
	client.BotClosingMessage = "awww :("

	client.HandleQuit()
}
