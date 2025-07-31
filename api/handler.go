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
	"codeberg.org/dimkauzh/nando/internal/trita"
	"github.com/bwmarrin/discordgo"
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
