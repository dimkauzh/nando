package nando

import "github.com/bwmarrin/discordgo"

func (client *Client) GetGuildID() string {
  guildID := make(chan string, 1)

  client.DGBot.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
    if i.Type != discordgo.InteractionApplicationCommand {
      guildID <- i.GuildID
    }
  })

  return <-guildID
}

