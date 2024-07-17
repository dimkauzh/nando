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
	Guilded  any
	Telegram any
}

type NandoIDType struct {
	Discord  string
	Guilded  string
	Telegram string
}

