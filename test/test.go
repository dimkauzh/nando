package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/vuelto-org/nando/api"
)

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
	_ = gi

	client, err := nando.NewNandoClient(nando.Config{
		Discord: nando.Platform{
			Enabled: true,
			Token:   tk,
			GuildID: "",
			Prefix:  "!",
		},
		})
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
		c.SendMessageInChannel(m.ChannelID, "Pong!")
	}

	if m.Content == "pong" {
		c.SendMessageInChannel(m.ChannelID, "Ping!")
	}
	if strings.ToLower(m.Content) == "walter white" {
		c.SendMessageInChannel(m.ChannelID, "Walter Black")
	}
	if m.Content == "delete all commands" {
		fmt.Println("Deleting commands")
		c.RemoveAllCommands()
	}
}
