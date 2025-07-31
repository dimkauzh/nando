package nando

func (client *Client) KickGuildMember(guildid string, userid string, reason string) error {
	return client.Config.Discord.Session.GuildMemberDeleteWithReason(guildid, userid, reason)
}

func (client *Client) BanGuildMember(guildid string, userid string, reason string, deleteMessages int) error {
	return client.Config.Discord.Session.GuildBanCreateWithReason(guildid, userid, reason, deleteMessages)
}
