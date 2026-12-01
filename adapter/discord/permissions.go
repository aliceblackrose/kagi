// Package discord translates Discord permission bitfields to Kagi nodes.
// It is a raw codec, not a Discord effective-permission calculator.
package discord

import "github.com/aliceblackrose/kagi"

// Canonical permission nodes. Names are stable independently of Discord UI labels.
const (
	CreateInstantInvite			kagi.Node = "discord.invite.create"
	KickMembers				kagi.Node = "discord.member.kick"
	BanMembers				kagi.Node = "discord.member.ban"
	Administrator				kagi.Node = "discord.administrator"
	ManageChannels				kagi.Node = "discord.channel.manage"
	ManageGuild				kagi.Node = "discord.guild.manage"
	AddReactions				kagi.Node = "discord.message.reaction.add"
	ViewAuditLog				kagi.Node = "discord.guild.view_audit_log"
	PrioritySpeaker				kagi.Node = "discord.voice.priority_speaker"
	Stream					kagi.Node = "discord.voice.stream"
	ViewChannel				kagi.Node = "discord.channel.view"
	SendMessages				kagi.Node = "discord.message.send"
	SendTTSMessages				kagi.Node = "discord.message.send_tts"
	ManageMessages				kagi.Node = "discord.message.manage"
	EmbedLinks				kagi.Node = "discord.message.embed_links"
	AttachFiles				kagi.Node = "discord.message.attach_files"
	ReadMessageHistory			kagi.Node = "discord.message.history.read"
	MentionEveryone				kagi.Node = "discord.message.mention_everyone"
	UseExternalEmojis			kagi.Node = "discord.message.use_external_emojis"
	ViewGuildInsights			kagi.Node = "discord.guild.view_insights"
	Connect					kagi.Node = "discord.voice.connect"
	Speak					kagi.Node = "discord.voice.speak"
	MuteMembers				kagi.Node = "discord.voice.member.mute"
	DeafenMembers				kagi.Node = "discord.voice.member.deafen"
	MoveMembers				kagi.Node = "discord.voice.member.move"
	UseVAD					kagi.Node = "discord.voice.use_vad"
	ChangeNickname				kagi.Node = "discord.member.nickname.change"
	ManageNicknames				kagi.Node = "discord.member.nickname.manage"
	ManageRoles				kagi.Node = "discord.role.manage"
	ManageWebhooks				kagi.Node = "discord.webhook.manage"
	ManageGuildExpressions			kagi.Node = "discord.guild.expression.manage"
	UseApplicationCommands			kagi.Node = "discord.application.command.use"
	RequestToSpeak				kagi.Node = "discord.stage.request_to_speak"
	ManageEvents				kagi.Node = "discord.event.manage"
	ManageThreads				kagi.Node = "discord.thread.manage"
	CreatePublicThreads			kagi.Node = "discord.thread.public.create"
	CreatePrivateThreads			kagi.Node = "discord.thread.private.create"
	UseExternalStickers			kagi.Node = "discord.message.use_external_stickers"
	SendMessagesInThreads			kagi.Node = "discord.thread.message.send"
	UseEmbeddedActivities			kagi.Node = "discord.application.activity.use"
	ModerateMembers				kagi.Node = "discord.member.moderate"
	ViewCreatorMonetizationAnalytics	kagi.Node = "discord.guild.view_creator_monetization_analytics"
	UseSoundboard				kagi.Node = "discord.voice.soundboard.use"
	CreateGuildExpressions			kagi.Node = "discord.guild.expression.create"
	CreateEvents				kagi.Node = "discord.event.create"
	UseExternalSounds			kagi.Node = "discord.voice.use_external_sounds"
	SendVoiceMessages			kagi.Node = "discord.message.send_voice"
	SetVoiceChannelStatus			kagi.Node = "discord.voice.channel.status.set"
	SendPolls				kagi.Node = "discord.message.poll.send"
	UseExternalApps				kagi.Node = "discord.application.external.use"
	PinMessages				kagi.Node = "discord.message.pin"
	BypassSlowmode				kagi.Node = "discord.channel.bypass_slowmode"
)

// Flag describes one documented Discord permission bit.
type Flag struct {
	Node kagi.Node
	Mask uint64
}

// flags is ordered by bit index. Bit 47 is not assigned in the documented table.
var flags = [...]Flag{
	{CreateInstantInvite, 1 << 0},
	{KickMembers, 1 << 1},
	{BanMembers, 1 << 2},
	{Administrator, 1 << 3},
	{ManageChannels, 1 << 4},
	{ManageGuild, 1 << 5},
	{AddReactions, 1 << 6},
	{ViewAuditLog, 1 << 7},
	{PrioritySpeaker, 1 << 8},
	{Stream, 1 << 9},
	{ViewChannel, 1 << 10},
	{SendMessages, 1 << 11},
	{SendTTSMessages, 1 << 12},
	{ManageMessages, 1 << 13},
	{EmbedLinks, 1 << 14},
	{AttachFiles, 1 << 15},
	{ReadMessageHistory, 1 << 16},
	{MentionEveryone, 1 << 17},
	{UseExternalEmojis, 1 << 18},
	{ViewGuildInsights, 1 << 19},
	{Connect, 1 << 20},
	{Speak, 1 << 21},
	{MuteMembers, 1 << 22},
	{DeafenMembers, 1 << 23},
	{MoveMembers, 1 << 24},
	{UseVAD, 1 << 25},
	{ChangeNickname, 1 << 26},
	{ManageNicknames, 1 << 27},
	{ManageRoles, 1 << 28},
	{ManageWebhooks, 1 << 29},
	{ManageGuildExpressions, 1 << 30},
	{UseApplicationCommands, 1 << 31},
	{RequestToSpeak, 1 << 32},
	{ManageEvents, 1 << 33},
	{ManageThreads, 1 << 34},
	{CreatePublicThreads, 1 << 35},
	{CreatePrivateThreads, 1 << 36},
	{UseExternalStickers, 1 << 37},
	{SendMessagesInThreads, 1 << 38},
	{UseEmbeddedActivities, 1 << 39},
	{ModerateMembers, 1 << 40},
	{ViewCreatorMonetizationAnalytics, 1 << 41},
	{UseSoundboard, 1 << 42},
	{CreateGuildExpressions, 1 << 43},
	{CreateEvents, 1 << 44},
	{UseExternalSounds, 1 << 45},
	{SendVoiceMessages, 1 << 46},
	{SetVoiceChannelStatus, 1 << 48},
	{SendPolls, 1 << 49},
	{UseExternalApps, 1 << 50},
	{PinMessages, 1 << 51},
	{BypassSlowmode, 1 << 52},
}

// Flags returns a copy of the catalog in ascending bit order.
func Flags() []Flag {
	return append([]Flag(nil), flags[:]...)
}
