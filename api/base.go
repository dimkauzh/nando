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

	UserID  string
	GuildID string

	BotRunningMessage    string
	BotConnectingMessage string
	BotClosingMessage    string

	AllCommands []Command
}

func NewNandoClient(token string, guildid string) (*Client, error) {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	client := &Client{
		Token:   token,
		DGBot:   dg,
		GuildID: guildid,
	}

	if guildid == "none" {
		client.GuildID = ""
	}

	return client, nil
}

func (client *Client) Connect() {
	client.DGBot.Identify.Intents = discordgo.IntentsAll

	if client.BotConnectingMessage != "" {
		fmt.Println(client.BotConnectingMessage)
	}

	err := client.DGBot.Open()
	if err != nil {
		log.Fatalf("Error opening connection to Discord %s", err)
	}

	client.UserID = client.DGBot.State.User.ID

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

	client.DGBot.Close()
}
