package nando

import (
	"github.com/bwmarrin/discordgo"
)

type Command struct {
  Name string
  Description string
  Responce any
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
  commands := discordgo.ApplicationCommand{
        Name:        Command.Name,
        Description: Command.Description,
        Type:        discordgo.ChatApplicationCommand,
  }

  _, err := interaction.Client.DGBot.ApplicationCommandCreate(interaction.Client.UserID, interaction.GuildID, &commands)
  if err != nil {
    return err
  }

  return nil
}

func (interaction *Interaction) RegisterCommand(CommandStruct Command) error {
  name := CommandStruct.Name
  responce := CommandStruct.Responce.(string)

  if interaction.DGInteractionCreate.ApplicationCommandData().Name == name {
    err := interaction.Client.DGBot.InteractionRespond(interaction.DGInteractionCreate.Interaction, &discordgo.InteractionResponse{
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
