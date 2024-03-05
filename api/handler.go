package nando

import (
	"github.com/bwmarrin/discordgo"
	"github.com/vuelto-org/nando/internal/trita"
)

func (client *Client) AddHandler(YourFunc any) {
  funcArg := trita.NewTritaValue(YourFunc)  

  if funcArg.TypeArgument(1) == trita.YourType((*Message)(nil)) {
    client.DGBot.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
      msg := &Message{
        AuthorID: m.Author.ID,
        Content: m.Content,
        ChannelID: m.ChannelID,
        Username: m.Author.Username,
        Email: m.Author.Email,
      }

      client.UserID = s.State.User.ID

      funcArg.Call(client, msg)
    })

  } else if funcArg.TypeArgument(1) == trita.YourType((*Interaction)(nil)) {
    client.DGBot.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
      inter := &Interaction{
        GuildID: i.GuildID,
        Client: client,

        DGInteractionCreate: i,
      }

      client.UserID = s.State.User.ID


      funcArg.Call(client, inter)
    })
  }
}
