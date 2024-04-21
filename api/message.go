package nando

import (
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/vuelto-org/nando/internal/trita"
)

type Message struct {
	DGMessageCreate *discordgo.MessageCreate

	AuthorID  string
	Username  string
	Content   string
	ChannelID string
	Email     string
}

func (client *Client) SendMessageInChannel(ChannelID string, Message any) {
	if trita.YourType(Message) == trita.YourType("") {
		client.DGBot.ChannelMessageSend(ChannelID, Message.(string))
	} else if trita.YourType(Message) == trita.YourType(Embed{}) {
		client.DGBot.ChannelMessageSendEmbed(ChannelID, Message.(*discordgo.MessageEmbed))
	} else {
		log.Fatalln("Type Unknown")
	}
}
