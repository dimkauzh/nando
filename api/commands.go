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
	ID          string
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
	var options []*discordgo.ApplicationCommandOption

	for _, args := range Command.Arguments {
		option := discordgo.ApplicationCommandOption{
			Type:        args.ReturnType.Discord,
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
	cmd, err := client.DGBot.ApplicationCommandCreate(client.UserID, client.GuildID, &commands)
	if err != nil {
		return err
	}
	Command.ID = cmd.ID

	return nil
}

func (interaction *Interaction) RegisterCommand(CommandStruct Command) error {
	name := CommandStruct.Name

	if trita.YourType(CommandStruct.Response) == trita.YourType("") {
		responce := CommandStruct.Response.(string)

		if interaction.DGInteractionCreate.ApplicationCommandData().Name == name {
			err := interaction.Session.InteractionRespond(interaction.DGInteractionCreate.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: responce,
				},
			})
			if err != nil {
				return err
			}
		}
	} else if trita.YourType(CommandStruct.Response) == trita.YourType(Embed{}) {
		responce := CommandStruct.Response.(Embed).Compile()

		if interaction.DGInteractionCreate.ApplicationCommandData().Name == name {
			err := interaction.Session.InteractionRespond(interaction.DGInteractionCreate.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Embeds: []*discordgo.MessageEmbed{responce.DGMessageEmbed},
				},
			})
			if err != nil {
				return err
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
	var returnValue any
	if interaction.DGInteractionCreate.ApplicationCommandData().Name == YourCommand.Name {
		for _, option := range interaction.DGInteractionCreate.ApplicationCommandData().Options {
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

func (client *Client) RemoveCommand(command Command) error {
	err := client.DGBot.ApplicationCommandDelete(client.UserID, client.GuildID, command.ID)
	if err != nil {
		return err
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
	registeredCommands, err := client.DGBot.ApplicationCommands(client.UserID, client.GuildID)
	if err != nil {
		return err
	}

	for _, rcmd := range registeredCommands {
		err := client.DGBot.ApplicationCommandDelete(client.UserID, client.GuildID, rcmd.ID)
		if err != nil {
			return err
		}
	}
	return nil
}
