/*
 * Copyright (C) 2024 Dima (@dimkauzh)
 *
 * This file is part of the Nando project, licensed under the Vuelto License V1.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

package nando

import (
	"log"

	"codeberg.org/dimkauzh/nando/internal/trita"
	"github.com/bwmarrin/discordgo"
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
	MessageID NandoMessageType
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
			sentMessage.MessageID.Discord, _ = client.Config.Discord.Session.ChannelMessageSend(ChannelID, message)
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
			sentmessage.Client.Config.Discord.Session.ChannelMessageEdit(sentmessage.ChannelID.Discord, sentmessage.MessageID.Discord.ID, message)
		} else if trita.YourType(Message) == trita.YourType(Embed{}) {
			Message.(Embed).Compile()
			sentmessage.Client.Config.Discord.Session.ChannelMessageEditEmbed(sentmessage.ChannelID.Discord, sentmessage.MessageID.Discord.ID, Message.(Embed).PlatformEmbed.Discord.(*discordgo.MessageEmbed))
		} else {
			log.Fatalln("Type Unknown")
		}

	}
}
