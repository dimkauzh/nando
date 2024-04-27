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
		message := Message.(string)
		client.DGBot.ChannelMessageSend(ChannelID, message)
	} else if trita.YourType(Message) == trita.YourType(Embed{}) {
		message := Message.(Embed).Compile()
		client.DGBot.ChannelMessageSendEmbed(ChannelID, message.DGMessageEmbed)
	} else {
		log.Fatalln("Type Unknown")
	}
}
