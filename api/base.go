package nando

import (
	"fmt"
	"log"

	"os"
	"os/signal"
	"syscall"

	"github.com/Goscord/goscord/goscord/gateway"
)

type Client struct {
	Token string
	DGBot *gateway.Session

	UserID string

	BotRunningMessage string
	BotClosingMessage string
}

func NewNandoClient(token string) (*Client, error) {
  dg, err := core.NewBot(core.BotConfig{
		Token: token,
	})
	
  if err != nil {
		return nil, err
	}

	return &Client{
    Token: token,
    DGBot: dg,
  }, nil
}

func (client *Client) HandleQuit() {
  err := client.DGBot.Connect()
	if err != nil {
		log.Fatalln("Error connecting to Discord Gateway: ", err)
		return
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
