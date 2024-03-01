package nando

import "github.com/bwmarrin/discordgo"

type Command struct {
  Name string
  Description string
}

func (client *Client) NewCommands(GuildID string, Commands []Command) error {
  for _, cmd := range Commands {
    commands := discordgo.ApplicationCommand{
        Name:        cmd.Name,
        Description: cmd.Description,
        Type:        discordgo.ChatApplicationCommand, 
    }
    _, err := client.DGBot.ApplicationCommandCreate(client.UserID, GuildID, &commands)
    if err != nil {
      return err
    }
  }
  return nil
}

func (client *Client) NewCommand(GuildID string, Command Command) error {
  commands := discordgo.ApplicationCommand{
        Name:        Command.Name,
        Description: Command.Description,
        Type:        discordgo.ChatApplicationCommand, 
  }

  _, err := client.DGBot.ApplicationCommandCreate(client.UserID, GuildID, &commands)
  if err != nil {
    return err
  }

  return nil
}
