package nando

import (
	"github.com/bwmarrin/discordgo"
	"github.com/vuelto-org/nando/internal/trita"
)

func (client *Client) AddHandler(YourFunc any) {
  funcArg := trita.NewTritaValue(YourFunc)  

  if funcArg.TypeArgument(1) == trita.YourType((*Message)(nil)) {
    client.DGBot.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
      msg := &Message{}

      msg.AuthorID = m.Author.ID
      msg.Content = m.Content
      msg.ChannelID = m.ChannelID
      msg.Username = m.Author.Username
      msg.Email = m.Author.Email

      client.UserID = s.State.User.ID

      funcArg.Call(client, msg)
    })
  }
}
