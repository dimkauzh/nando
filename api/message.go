package nando

import (
  "log"
	"github.com/bwmarrin/discordgo"
)

type Message struct {
  DGMessageCreate *discordgo.MessageCreate

  AuthorID   string
  Username   string
  Content    string
  ChannelID  string
  Email      string
}

func (client *Client) SendMessageInChannel(ChannelID string, Message interface{}) {
  v1, isString := Message.(string)
  log.Print(v1)
  if isString {
  client.DGBot.ChannelMessageSend(ChannelID, v1)
}
v2, isEmbed := Message.(*discordgo.MessageEmbed)
  log.Print(v2)
  if isEmbed {
    // send it
    client.DGBot.ChannelMessageSendEmbed(ChannelID, v2)
  }else {
    
    log.Fatal("Unkown Message Type")
  }
  
}
