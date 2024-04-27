package nando

import (
	"github.com/bwmarrin/discordgo"
	"log"
	"strconv"
)

type EmbedAuthor struct {
	Author     string
	AuthorURl  string
	AuthorIcon string
}

type Body struct {
	Title    string
	Content  string
	TitleURL string
}
type Footer struct {
	Text       string
	FooterIcon string
}

type Field struct {
	Title   string
	Content string
	Inline  bool
}

type Embed struct {
	Author EmbedAuthor
	Body   Body
	Footer Footer
	Fields []Field
	Color  int

	DGMessageEmbed *discordgo.MessageEmbed
}

func (e Embed) Compile() Embed {
	embed := &discordgo.MessageEmbed{
		Title:       e.Body.Title,
		Description: e.Body.Content,
		Color:       e.Color,
		Fields:      nil,
		Author:      nil,
		Footer: &discordgo.MessageEmbedFooter{
			Text:    e.Footer.Text,
			IconURL: e.Footer.FooterIcon,
		},
		Image:     nil,
		Thumbnail: nil,
		URL:       e.Body.TitleURL,
	}

	embed.Author = &discordgo.MessageEmbedAuthor{
		Name:    e.Author.Author,
		URL:     e.Author.AuthorURl,
		IconURL: e.Author.AuthorIcon,
	}

	fields := make([]*discordgo.MessageEmbedField, 0)
	for _, field := range e.Fields {
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:   field.Title,
			Value:  field.Content,
			Inline: field.Inline,
		})
	}
	embed.Fields = fields

	e.DGMessageEmbed = embed
	return e
}

func RGB(r, g, b uint8) int {
	return int(r)<<16 | int(g)<<8 | int(b)
}

func Hex(hexColor string) int {
	if hexColor[0] == '#' {
		hexColor = hexColor[1:]
	}

	colorInt, err := strconv.ParseInt(hexColor, 16, 32)
	if err != nil {
		log.Fatal("Invalid hex code")
		return 0
	}

	return int(colorInt)
}
