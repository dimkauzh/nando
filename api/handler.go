package nando

import (
	"github.com/bwmarrin/discordgo"
	"github.com/vuelto-org/nando/internal/trita"
)

func (client *Client) AddHandler(YourFunc any) {
	funcArg := trita.NewTritaValue(YourFunc)

	if funcArg.TypeArgument(1) == trita.YourType((*Message)(nil)) {
		if client.Config.Discord.Enabled {
			client.Config.Discord.Session.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
				msg := &Message{
					AuthorID:  m.Author.ID,
					Content:   m.Content,
					ChannelID: m.ChannelID,
					Username:  m.Author.Username,
					Email:     m.Author.Email,

					Client: client,
				}
				msg.Platform.Discord = m
				client.Config.Discord.UserID = s.State.User.ID

				funcArg.Call(client, msg)
			})
		}

	} else if funcArg.TypeArgument(1) == trita.YourType((*Interaction)(nil)) {
		if client.Config.Discord.Enabled {
			client.Config.Discord.Session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
				inter := &Interaction{
					Client: client,
				}

				inter.Interaction.Discord = i

				client.Config.Discord.UserID = s.State.User.ID

				funcArg.Call(client, inter)
			})
		}
	}
}
