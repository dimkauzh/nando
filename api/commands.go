package nando

import (
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/vuelto-org/nando/internal/trita"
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
	}

	return nil
}

func (interaction *Interaction) RegisterCommand(CommandStruct Command) error {
	name := CommandStruct.Name

	if trita.YourType(CommandStruct.Response) == trita.YourType("") {
		responce := CommandStruct.Response.(string)

		if interaction.Client.Config.Discord.Enabled {
			interactionCreate := interaction.Interaction.Discord.(discordgo.InteractionCreate)

			if interactionCreate.ApplicationCommandData().Name == name {
				err := interaction.Client.Config.Discord.Session.InteractionRespond(interactionCreate.Interaction, &discordgo.InteractionResponse{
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
	} else if trita.YourType(CommandStruct.Response) == trita.YourType(Embed{}) {
		responce := CommandStruct.Response.(Embed).Compile()

		if interaction.Client.Config.Discord.Enabled {
			interactionCreate := interaction.Interaction.Discord.(discordgo.InteractionCreate)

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
	if client.Config.Discord.Enabled {
		err := client.Config.Discord.Session.ApplicationCommandDelete(client.Config.Discord.UserID, client.Config.Discord.GuildID, command.ID.Discord.(string))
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

func (client *Client) RemoveAllCommands() error {
	if client.Config.Discord.Enabled {
		registeredCommands, err := client.Config.Discord.Session.ApplicationCommands(client.Config.Discord.UserID, client.Config.Discord.GuildID)
		if err != nil {
			return err
		}

		for _, rcmd := range registeredCommands {
			err := client.Config.Discord.Session.ApplicationCommandDelete(client.Config.Discord.UserID, client.Config.Discord.GuildID, rcmd.ID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
