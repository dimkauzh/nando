package nando

import "github.com/bwmarrin/discordgo"

type Argument struct {
	Name        string
	Description string
	Required    bool
	ReturnType  NandoType
}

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
	Discord  discordgo.ApplicationCommandOptionType
	Guilded  any
	Telegram any
}
