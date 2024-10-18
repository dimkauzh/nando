package main

import (
	nando "github.com/vuelto-org/nando/api"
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

	client, err := nando.NewNandoClient(nando.Config{
		Discord: nando.Platform{
			Enabled: true,
			Token:   tk,
			GuildID: gd,
			Prefix:  "!",
		},
	})

	client.Connect()

	// Optional, added this for fun
	client.BotRunningMessage = "yay :)"
	client.BotConnectingMessage = "cmon :|"
	client.BotClosingMessage = "awww :("

	client.HandleQuit()
}
