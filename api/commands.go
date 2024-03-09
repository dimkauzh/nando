package nando

import (
	"github.com/bwmarrin/discordgo"
)

type Command struct {
	Name        string
	Description string
	Responce    any
	Arguments   []Argument
}

func (interaction *Interaction) NewCommands(Commands []Command) error {
	for _, cmd := range Commands {
		err := interaction.NewCommand(cmd)
		if err != nil {
			return err
		}
	}
	return nil
}
func (interaction *Interaction) NewCommand(Command Command) error {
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
	go func() error {
		_, err := interaction.Session.ApplicationCommandCreate(interaction.Client.UserID, interaction.GuildID, &commands)
		if err != nil {
			return err
		}
		return nil
	}()
	return nil

}

func (interaction *Interaction) RegisterCommand(CommandStruct Command) error {
	name := CommandStruct.Name
	responce := CommandStruct.Responce.(string)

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
