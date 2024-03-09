package main

import (
	"log"
	"strings"

	"github.com/vuelto-org/nando/api"
)

func main() {
	tk, err := nando.LoadToken("token")
	if err != nil {
		log.Fatalf("Err loading env file: %s", err)
	}

	client, err := nando.NewNandoClient(tk)
	if err != nil {
		log.Fatalf("Error creating new Client: %s", err)
	}

	client.BotRunningMessage = "yay :)"
	client.BotClosingMessage = "awww :("

	client.AddHandler(newCommands)

	client.HandleQuit()
}

func messageCreate(c *nando.Client, m *nando.Message) {
	if m.AuthorID == c.UserID {
		return
	}

	if m.Content == "ping" {
		c.SendMessageInChannel(m.ChannelID, "Pong!")
	}

	if m.Content == "pong" {
		c.SendMessageInChannel(m.ChannelID, "Ping!")
	}
	if strings.ToLower(m.Content) == "walter white" {
		c.SendMessageInChannel(m.ChannelID, "Walter Black")
	}
}

func newCommands(c *nando.Client, i *nando.Interaction) {
	myCommands := []nando.Command{
		{
			Name:        "waaaaa",
			Description: "Arguments go waaaaaaaaa",
			Responce:    "Hell waaaa",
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
			Responce:    "Hell weeee",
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
			Responce:    "Hell wooooo",
			Arguments: []nando.Argument{
				{
					Name:        "arguments",
					Description: "First agument",
					ReturnType:  nando.TypeString,
					Required:    true,
				},
			},
		},
	}

	err := i.NewCommands(myCommands)
	if err != nil {
		log.Fatalf("Command could not be created %s", err)
	}

	err = i.RegisterCommands(myCommands)
	if err != nil {
		log.Fatalf("Command could not be found or registed %s", err)
	}

}
