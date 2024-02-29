package nando

import "github.com/bwmarrin/discordgo"

type Message struct {
  DGMessageCreate *discordgo.MessageCreate

  AuthorID   string
  Username   string
  Content    string
  ChannelID  string
  Email      string
}

func (client *Client) SendMessageInChannel(ChannelID string, Message string) {
  client.DGBot.ChannelMessageSend(ChannelID, Message)
}
