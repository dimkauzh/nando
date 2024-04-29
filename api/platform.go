package nando

import "github.com/bwmarrin/discordgo"

type Config struct {
	Discord  Platform
	Guilded  Platform
	Telegram Platform
}

type Platform struct {
	Enabled bool
	Token   string
	GuildID string
	UserID  string

	Session *discordgo.Session
}
