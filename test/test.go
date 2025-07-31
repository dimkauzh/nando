/*
 * Copyright (C) 2024 Dima (@dimkauzh)
 *
 * This file is part of the Nando project, licensed under the Vuelto License V1.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

package main

import (
	"log"
	"strings"

	nando "codeberg.org/dimkauzh/nando/api"
)

var ct *nando.Client = nil
var gd string = ""

var myCommands = []nando.Command{
	{
		Name:        "waaaaa",
		Description: "Arguments go waaaaaaaaa",
		Response:    "Hell waaaa",
		Arguments: []nando.Argument{
			{
				Name:        "arguments",
				Description: "First agument",
				ReturnType:  nando.TypeString,
				Required:    true,
			},
		},
	},
	{
		Name:        "weeeeeee",
		Description: "Arguments go weeeeeee",
		Response:    "Hell weeee",
		Arguments: []nando.Argument{
			{
				Name:        "arguments",
				Description: "First agument",
				ReturnType:  nando.TypeString,
				Required:    true,
			},
		},
	},
	{
		Name:        "wooooo",
		Description: "Arguments go wooooooo",
		Response:    "Hell wooooo",
		Arguments: []nando.Argument{
			{
				Name:        "arguments",
				Description: "First agument",
				ReturnType:  nando.TypeString,
				Required:    true,
			},
		},
	},
	{
		Name:        "goos",
		Description: "HIIIIII GOOOOOSY GOOS",
		Response:    "I LOVE GOOS <3",
	},
	{
		Name:        "froxcey",
		Description: "LETSGOOOOO",
		Response:    "# ZIG AND NEOVIM LETSGOOOO",
	},
	{
		Name:        "froggy",
		Description: "frogyy little froggy, jumping on a bed",
		Response:    "https://tenor.com/view/frog-dancing-dance-moves-grooves-moves-gif-17121666",
	},
	{
		Name:        "minor-inconvenience",
		Description: "VETTEL IS LEADING THE RACE",
		Response:    "https://tenor.com/view/f1-gif-8687200129990498193",
	},
	{
		Name:        "function",
		Description: "testing functions",
		Response: func() {
			log.Println("Hello")
		},
	},
	{
		Name:        "clean",
		Description: "cleaning the command list",
		Response: func() {
			ct.RemoveAllCommands(gd)
		},
	},
	{
		Name:        "embed",
		Description: "testing embeds + commands",
		Response: nando.Embed{
			Body: nando.Body{
				Content: "Testing the balls",
			},
			Footer: nando.Footer{
				Text: "bye bye",
			},
		},
	},
}

func main() {
	tk, err := nando.LoadFromEnv("token")
	if err != nil {
		log.Fatalf("Err loading env file: %s", err)
		panic(err)
	}

	gi, err := nando.LoadFromEnv("guildid")
	if err != nil {
		log.Fatalf("Err loading env file: %s", err)
	}
	gd = gi

	client, err := nando.NewNandoClient(nando.Config{
		Discord: nando.Platform{
			Enabled: true,
			Token:   tk,
			GuildID: gi,
			Prefix:  "!",
		},
	})
	ct = client

	if err != nil {
		log.Fatalf("Error creating new Client: %s", err)
	}

	client.BotRunningMessage = "yay :)"
	client.BotConnectingMessage = "cmon :|"
	client.BotClosingMessage = "awww :("

	client.Connect()

	err = client.NewCommands(myCommands)
	if err != nil {
		log.Fatalf("Command could not be created %s", err)
	}

	client.AddHandler(func(c *nando.Client, i *nando.Interaction) {
		err := i.RegisterCommands(myCommands)
		if err != nil {
			log.Fatalf("Command could not be found or registed %s", err)
		}
	})
	client.AddHandler(messageCreate)

	client.HandleQuit()
}

func messageCreate(c *nando.Client, m *nando.Message) {
	m.OverlookBotMessages()

	if m.Content == "ping" {
		mm := c.SendMessageInChannel(m.ChannelID, "Pong!")
		mm.Edit("Pong! Pong!")
	}

	if m.Content == "pong" {
		c.SendMessageInChannel(m.ChannelID, "Ping!")
	}
	if strings.ToLower(m.Content) == "walter white" {
		c.SendMessageInChannel(m.ChannelID, "Walter Black")
	}
	if m.Content == "dl" {
		c.SendMessageInChannel(m.ChannelID, "Deleting all commands")
		c.RemoveAllCommands("")
		c.RemoveAllCommands(c.Config.Discord.GuildID)
	}
}
