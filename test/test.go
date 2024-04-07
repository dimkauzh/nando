package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/vuelto-org/nando/api"
)

func main() {
	tk, err := nando.LoadToken("token")
	if err != nil {
		log.Fatalf("Err loading env file: %s", err)
	}

	client, err := nando.NewNandoClient(tk)
	if err != nil {
		log.Fatalf("Error creating new Client: %s", err)
	}

	client.BotRunningMessage = "yay :)"
	client.BotClosingMessage = "awww :("

	client.AddHandler(newCommands)
  var embed nando.Embed
  author := nando.EmbedAuthor{
    Author: "Balls",
    AuthorURl: "https://youtube.com",
    AuthorIcon: "",
  }

  body := nando.Body{
    Title: "Balls",
    Content: "More Balls",
    TitleURL: "https://youtube.com",
  }

  footer := nando.Footer{
    Text: "BBalls",
    FooterIcon: "",
  }
  embed.Author = author
  embed.Body = body
  embed.Footer = footer
  
   embed.Fields = []nando.Field{nando.Field{
    Title: "Field",
    Content: "BBalls",
    Inline: false,
  },
  nando.Field{
    Title: "Field2",
    Content: "BBalls",
    Inline: true,
  },

}

  embed.Color = nando.Hex("#a903fc")
  client.SendMessageInChannel("1212849534397583360", nando.CompileEmbed(embed))
	client.HandleQuit()
}

func messageCreate(c *nando.Client, m *nando.Message) {
	if m.AuthorID == c.UserID {
		return
	}

	if m.Content == "ping" {
    fmt.Print("Pinf")
		c.SendMessageInChannel(m.ChannelID, "Pong!")
	}

	if m.Content == "pong" {
		c.SendMessageInChannel(m.ChannelID, "Ping!")
	}
	if strings.ToLower(m.Content) == "walter white" {
		c.SendMessageInChannel(m.ChannelID, "Walter Black")
	}
  if strings.ToLower(m.Content) == "embed"{
  var embed nando.Embed
  author := nando.EmbedAuthor{
    Author: "Balls",
    AuthorURl: "https://youtube.com",
    AuthorIcon: "",
  }

  body := nando.Body{
    Title: "Balls",
    Content: "More Balls",
    TitleURL: "",
  }

  footer := nando.Footer{
    Text: "BBalls",
    FooterIcon: "",
  }
  embed.Author = author
  embed.Body = body
  embed.Footer = footer
  
   embed.Fields = []nando.Field{nando.Field{
    Title: "Field",
    Content: "BBalls",
    Inline: false,
  },
}

  embed.Color = 0x00ff00
  fmt.Print(nando.CompileEmbed(embed))
  c.SendMessageInChannel(m.ChannelID, nando.CompileEmbed(embed))
  }
}

func newCommands(c *nando.Client, i *nando.Interaction) {
  var embed nando.Embed
  author := nando.EmbedAuthor{
    Author: "Balls",
    AuthorURl: "https://youtube.com",
    AuthorIcon: "",
  }

  body := nando.Body{
    Title: "Balls",
    Content: "More Balls",
    TitleURL: "https://youtube.com",
  }

  footer := nando.Footer{
    Text: "BBalls",
    FooterIcon: "",
  }
  embed.Author = author
  embed.Body = body
  embed.Footer = footer
  
   embed.Fields = []nando.Field{nando.Field{
    Title: "Field",
    Content: "BBalls",
    Inline: false,
  },
  nando.Field{
    Title: "Field2",
    Content: "BBalls",
    Inline: true,
  },

}

	myCommands := []nando.Command{
		{
			Name:        "waaaaa",
			Description: "Arguments go waaaaaaaaa",
			Response:    "Hell waaaa",
			Arguments: []nando.Argument{
				{
					Name:        "arguments",
					Description: "First agument",
					ReturnType:  nando.TypeString,
					Required:    true,
				},
			},
		},
		{
			Name:        "weeeeeee",
			Description: "Arguments go weeeeeee",
			Response:    "Hell weeee",
			Arguments: []nando.Argument{
				{
					Name:        "arguments",
					Description: "First agument",
					ReturnType:  nando.TypeString,
					Required:    true,
				},
			},
		},
		{
			Name:        "wooooo",
			Description: "Arguments go wooooooo",
			Response:    "Hell wooooo",
			Arguments: []nando.Argument{
				{
					Name:        "arguments",
					Description: "First agument",
					ReturnType:  nando.TypeString,
					Required:    true,
				},
			},
		},
    {
			Name:        "embed",
			Description: "Arguments go wooooooo",
			Response:    nando.CompileEmbed(embed),
    },
	}

	err := i.NewCommands(myCommands)
	if err != nil {
		log.Fatalf("Command could not be created %s", err)
	}

	err = i.RegisterCommands(myCommands)
	if err != nil {
		log.Fatalf("Command could not be found or registed %s", err)
	}

}
