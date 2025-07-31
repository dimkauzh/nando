/*
 * Copyright (C) 2024 Dima (@dimkauzh)
 *
 * This file is part of the Nando project, licensed under the Vuelto License V1.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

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
