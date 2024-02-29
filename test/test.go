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

  client.AddHandler(messageCreate)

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

  c.SendMessageInChannel("1212849534397583360", "User `" + m.Username + "` has sent: " + m.Content)

  if strings.ToLower(m.Content) == "walter white" {
    c.SendMessageInChannel(m.ChannelID, "Walter Black")
  }
}
