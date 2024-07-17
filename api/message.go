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

	Client *Client
}

type SentMessage struct {
	MessageID string
	ChannelID NandoIDType

	Client *Client
}

func (message *Message) OverlookBotMessages() {
	if message.AuthorID == message.Client.Config.Discord.UserID {
		return
	}
}

func (client *Client) SendMessageInChannel(ChannelID string, Message any) *SentMessage {
	sentMessage := &SentMessage{}
	sentMessage.ChannelID.Discord = ChannelID
	sentMessage.Client = client

	if client.Config.Discord.Enabled {
		if trita.YourType(Message) == trita.YourType("") {
			message := Message.(string)
			sentMessage.MessageID.Discord,  _ = client.Config.Discord.Session.ChannelMessageSend(ChannelID, message)
		} else if trita.YourType(Message) == trita.YourType(Embed{}) {
			message := Message.(Embed).Compile()
			sentMessage.MessageID.Discord, _ = client.Config.Discord.Session.ChannelMessageSendEmbed(ChannelID, message.PlatformEmbed.Discord.(*discordgo.MessageEmbed))
		} else {
			log.Fatalln("Type Unknown")
		}
	}
	return sentMessage 
}

func (sentmessage *SentMessage) Edit(Message any) {
	if sentmessage.Client.Config.Discord.Enabled {
		if trita.YourType(Message) == trita.YourType("") {
			message := Message.(string)
			sentmessage.Client.Config.Discord.Session.ChannelMessageEdit(sentmessage.ChannelID.Discord, sentmessage.MessageID.Discord.(*discordgo.Message), message) 
		} else if trita.YourType(Message) == trita.YourType(Embed{}) {
			message := Message.(Embed).Compile()
		} else {
			log.Fatalln("Type Unknown")
		}


	} 
}
