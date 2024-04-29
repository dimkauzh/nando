package nando

import (
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/vuelto-org/nando/internal/trita"
)

type Message struct {
	Platform NandoType

	AuthorID  string
	Username  string
	Content   string
	ChannelID string
	Email     string
}

func (message *Message) OverlookBotMessages(client *Client) {
	if message.AuthorID == client.Config.Discord.UserID {
		return
	}
}

func (client *Client) SendMessageInChannel(ChannelID string, Message any) {
	if client.Config.Discord.Enabled {
		if trita.YourType(Message) == trita.YourType("") {
			message := Message.(string)
			client.Config.Discord.Session.ChannelMessageSend(ChannelID, message)
		} else if trita.YourType(Message) == trita.YourType(Embed{}) {
			message := Message.(Embed).Compile()
			client.Config.Discord.Session.ChannelMessageSendEmbed(ChannelID, message.PlatformEmbed.Discord.(*discordgo.MessageEmbed))
		} else {
			log.Fatalln("Type Unknown")
		}
	}
}
