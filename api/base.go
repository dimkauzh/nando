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
  Token string
  DGBot *discordgo.Session

  UserID string

  BotRunningMessage string
  BotClosingMessage string
}


func NewNandoClient(token string) (*Client, error) {
  dg, err := discordgo.New("Bot " + token)
  if err != nil {
    return nil, err
  }

  client := &Client{
    Token: token,
    DGBot: dg,
    UserID: dg.State.User.ID,
  }

  return client, nil
}

func (client *Client) HandleQuit() {
	client.DGBot.Identify.Intents = discordgo.IntentsGuildMessages

  err := client.DGBot.Open()
	if err != nil {
		log.Fatalf("Error opening connection to Discord %s", err)
	}

  if client.BotRunningMessage != "" {
    fmt.Println(client.BotRunningMessage)
  }

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

  if client.BotClosingMessage != "" {
    fmt.Println("\n" + client.BotClosingMessage)
  }
  
  client.DGBot.Close()
}


