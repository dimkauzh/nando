package nando

import (
	"github.com/bwmarrin/discordgo"
)

var TypeInt = NandoType{
	Discord: discordgo.ApplicationCommandOptionInteger,
}
var TypeString = NandoType{
	Discord: discordgo.ApplicationCommandOptionString,
}
var TypeUser = NandoType{
	Discord: discordgo.ApplicationCommandOptionUser,
}

type NandoType struct {
	Discord  any
	Telegram any
}

type NandoIDType struct {
	Discord  string
	Telegram string
}

type NandoMessageType struct {
	Discord  *discordgo.Message
	Telegram any
}
