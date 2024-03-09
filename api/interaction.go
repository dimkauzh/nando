package nando

import "github.com/bwmarrin/discordgo"

type Interaction struct {
	DGInteractionCreate *discordgo.InteractionCreate
	Client              *Client

	Session *discordgo.Session

	GuildID string
}
