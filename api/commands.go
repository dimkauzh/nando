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
	"reflect"

	"codeberg.org/dimkauzh/nando/internal/trita"
	"github.com/bwmarrin/discordgo"
)

type Command struct {
	Name        string
	Description string
	Response    any
	Arguments   []Argument
	ID          NandoType
}

func (client *Client) NewCommands(Commands []Command) error {
	for _, cmd := range Commands {
		err := client.NewCommand(cmd)
		if err != nil {
			return err
		}
	}
	return nil
}
func (client *Client) NewCommand(Command Command) error {
	prefixHandler := func(prefix string, responce any) {
		if prefix != "" {
			client.AddHandler(func(c *Client, m *Message) {
				m.OverlookBotMessages()

				if m.Content == prefix+Command.Name {
					c.SendMessageInChannel(m.ChannelID, responce)
				}
			})
		}
	}

	if client.Config.Discord.Enabled {
		var options []*discordgo.ApplicationCommandOption

		for _, args := range Command.Arguments {
			option := discordgo.ApplicationCommandOption{
				Type:        args.ReturnType.Discord.(discordgo.ApplicationCommandOptionType),
				Name:        args.Name,
				Description: args.Description,
				Required:    args.Required,
			}

			options = append(options, &option)
		}
		commands := discordgo.ApplicationCommand{
			Name:        Command.Name,
			Type:        discordgo.ChatApplicationCommand,
			Description: Command.Description,
			Options:     options,
		}
		cmd, err := client.Config.Discord.Session.ApplicationCommandCreate(client.Config.Discord.UserID, client.Config.Discord.GuildID, &commands)
		if err != nil {
			return err
		}
		Command.ID.Discord = cmd.ID

		prefixHandler(client.Config.Discord.Prefix, Command.Response)
	}

	return nil
}

func (interaction *Interaction) RegisterCommand(Command Command) error {
	name := Command.Name
	config := interaction.Client.Config

	if trita.YourType(Command.Response) == trita.YourType("") {
		responce := Command.Response.(string)

		if config.Discord.Enabled {
			interactionCreate := interaction.Interaction.Discord.(*discordgo.InteractionCreate)

			if interactionCreate.ApplicationCommandData().Name == name {
				err := config.Discord.Session.InteractionRespond(interactionCreate.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: responce,
					},
				})
				if err != nil {
					return err
				}
			}
		}

	} else if trita.YourType(Command.Response) == trita.YourType(Embed{}) {
		responce := Command.Response.(Embed).Compile()

		if interaction.Client.Config.Discord.Enabled {
			interactionCreate := interaction.Interaction.Discord.(*discordgo.InteractionCreate)

			if interactionCreate.ApplicationCommandData().Name == name {
				err := interaction.Client.Config.Discord.Session.InteractionRespond(interactionCreate.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Embeds: []*discordgo.MessageEmbed{responce.PlatformEmbed.Discord.(*discordgo.MessageEmbed)},
					},
				})
				if err != nil {
					return err
				}
			}
		}
	} else if trita.YourType(Command.Response).(reflect.Type).Kind() == trita.Func {
		function := trita.NewTritaValue(Command.Response)
		interactionCreate := interaction.Interaction.Discord.(*discordgo.InteractionCreate)

		if interactionCreate.ApplicationCommandData().Name == name {
			if function.HasReturn() {
				returnValue := function.Call()

				err := config.Discord.Session.InteractionRespond(interactionCreate.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: returnValue[0].Interface().(string),
					},
				})
				if err != nil {
					return err
				}
			} else if !function.HasReturn() {
				function.Call()

				err := config.Discord.Session.InteractionRespond(interactionCreate.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "_**No response provided**_",
					},
				})
				if err != nil {
					return err
				}
			}
		}
	} else {
		log.Fatalf("Response type unknown.")
	}
	return nil
}

func (interaction *Interaction) RegisterCommands(CommandStruct []Command) error {
	for _, cmd := range CommandStruct {
		err := interaction.RegisterCommand(cmd)

		if err != nil {
			return err
		}
	}
	return nil
}

func (interaction *Interaction) ReceiveCommandArgs(YourCommand Command) any {
	if interaction.Client.Config.Discord.Enabled {
		var returnValue any
		interactionCreate := interaction.Interaction.Discord.(discordgo.InteractionCreate)

		if interactionCreate.ApplicationCommandData().Name == YourCommand.Name {
			for _, option := range interactionCreate.ApplicationCommandData().Options {
				switch option.Type {
				case discordgo.ApplicationCommandOptionString:
					returnValue = option.StringValue()
				case discordgo.ApplicationCommandOptionInteger:
					returnValue = option.IntValue()
				}
			}
		}
		return returnValue
	}
	return nil
}

func (client *Client) RemoveCommand(command Command) error {
	config := client.Config
	if client.Config.Discord.Enabled {
		err := config.Discord.Session.ApplicationCommandDelete(config.Discord.UserID, config.Discord.GuildID, command.ID.Discord.(string))
		if err != nil {
			return err
		}
	}
	return nil
}

func (client *Client) RemoveCommands(command []Command) error {
	for _, cmd := range command {
		err := client.RemoveCommand(cmd)
		if err != nil {
			return err
		}
	}
	return nil
}

func (client *Client) RemoveAllCommands(guild string) error {
	if client.Config.Discord.Enabled {
		guildRegisteredCommands, err := client.Config.Discord.Session.ApplicationCommands(client.Config.Discord.UserID, guild)
		if err != nil {
			return err
		}

		for _, rcmd := range guildRegisteredCommands {
			err := client.Config.Discord.Session.ApplicationCommandDelete(client.Config.Discord.UserID, guild, rcmd.ID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
