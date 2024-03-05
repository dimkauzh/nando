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

  c.SendMessageInChannel("1212849534397583360", "User `" + m.Username + "` has sent: " + m.Content)

  if strings.ToLower(m.Content) == "walter white" {
    c.SendMessageInChannel(m.ChannelID, "Walter Black")
  }
}

func newCommands(c *nando.Client, i *nando.Interaction) {
  myCommands := []nando.Command{
    {
      Name: "test",
      Description: "Sends a test message",
      Responce: "Test message!!! :regional_indicator_t: :regional_indicator_e: :regional_indicator_s: :regional_indicator_t:",
    },
    {
      Name: "hello",
      Description: "Sends a hello message",
      Responce: "Hello, I'm Nando! :wave:",
    },
    {
      Name: "yayaest",
      Description: "Sends a random message",
      Responce: "Hehe random message :skull:",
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
