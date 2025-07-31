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

package nando

import (
	"fmt"
	"log"

	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

type Client struct {
	BotRunningMessage    string
	BotConnectingMessage string
	BotClosingMessage    string

	AllCommands []Command

	Config Config
}

func NewNandoClient(config Config) (*Client, error) {
	client := &Client{
		Config: config,
	}

	if config.Discord.Enabled {
		dg, err := discordgo.New("Bot " + client.Config.Discord.Token)
		if err != nil {
			return nil, err
		}
		client.Config.Discord.Session = dg

		if client.Config.Discord.GuildID == "none" {
			client.Config.Discord.GuildID = ""
		}
	}

	return client, nil
}

func (client *Client) Connect() {
	if client.BotConnectingMessage != "" {
		fmt.Println(client.BotConnectingMessage)
	}
	if client.Config.Discord.Enabled {

		client.Config.Discord.Session.Identify.Intents = discordgo.IntentsAll

		err := client.Config.Discord.Session.Open()
		if err != nil {
			log.Fatalf("Error opening connection to Discord %s", err)
		}

		client.Config.Discord.UserID = client.Config.Discord.Session.State.User.ID
	}

}

func (client *Client) HandleQuit() {
	if client.BotRunningMessage != "" {
		fmt.Println(client.BotRunningMessage)
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	if client.BotClosingMessage != "" {
		fmt.Println("\n" + client.BotClosingMessage)
	}
	if client.Config.Discord.Enabled {
		client.Config.Discord.Session.Close()
	}
}
