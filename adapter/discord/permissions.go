// Package discord translates Discord permission bitfields to Kagi nodes.
// It is a raw codec, not a Discord effective-permission calculator.
package discord

import "github.com/aliceblackrose/kagi"

// Canonical permission nodes. Names are stable independently of Discord UI labels.
// Constants are untyped strings so they work with both kagi.Node and string APIs.
const (
	CreateInstantInvite = "discord.invite.create"
	KickMembers = "discord.member.kick"
	BanMembers = "discord.member.ban"
	Administrator = "discord.administrator"
	ManageChannels = "discord.channel.manage"
	ManageGuild = "discord.guild.manage"
	AddReactions = "discord.message.reaction.add"
	ViewAuditLog = "discord.guild.view_audit_log"
	PrioritySpeaker = "discord.voice.priority_speaker"
	Stream = "discord.voice.stream"
	ViewChannel = "discord.channel.view"
	SendMessages = "discord.message.send"
	SendTTSMessages = "discord.message.send_tts"
	ManageMessages = "discord.message.manage"
	EmbedLinks = "discord.message.embed_links"
	AttachFiles = "discord.message.attach_files"
	ReadMessageHistory = "discord.message.history.read"
	MentionEveryone = "discord.message.mention_everyone"
	UseExternalEmojis = "discord.message.use_external_emojis"
	ViewGuildInsights = "discord.guild.view_insights"
	Connect = "discord.voice.connect"
	Speak = "discord.voice.speak"
	MuteMembers = "discord.voice.member.mute"
	DeafenMembers = "discord.voice.member.deafen"
	MoveMembers = "discord.voice.member.move"
	UseVAD = "discord.voice.use_vad"
	ChangeNickname = "discord.member.nickname.change"
	ManageNicknames = "discord.member.nickname.manage"
	ManageRoles = "discord.role.manage"
	ManageWebhooks = "discord.webhook.manage"
	ManageGuildExpressions = "discord.guild.expression.manage"
	UseApplicationCommands = "discord.application.command.use"
	RequestToSpeak = "discord.stage.request_to_speak"
	ManageEvents = "discord.event.manage"
	ManageThreads = "discord.thread.manage"
	CreatePublicThreads = "discord.thread.public.create"
	CreatePrivateThreads = "discord.thread.private.create"
	UseExternalStickers = "discord.message.use_external_stickers"
	SendMessagesInThreads = "discord.thread.message.send"
	UseEmbeddedActivities = "discord.application.activity.use"
	ModerateMembers = "discord.member.moderate"
	ViewCreatorMonetizationAnalytics = "discord.guild.view_creator_monetization_analytics"
	UseSoundboard = "discord.voice.soundboard.use"
	CreateGuildExpressions = "discord.guild.expression.create"
	CreateEvents = "discord.event.create"
	UseExternalSounds = "discord.voice.use_external_sounds"
	SendVoiceMessages = "discord.message.send_voice"
	SetVoiceChannelStatus = "discord.voice.channel.status.set"
	SendPolls = "discord.message.poll.send"
	UseExternalApps = "discord.application.external.use"
	PinMessages = "discord.message.pin"
	BypassSlowmode = "discord.channel.bypass_slowmode"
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
