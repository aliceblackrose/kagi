# Kagi

A lightweight, platform-independent permission-node library for Go, with a native Discord permission codec. Designed to complement [Kitsune](https://github.com/aliceblackrose/kitsune).

Requires Go 1.23 or later. No third-party dependencies.

## Permission nodes

```go
import "github.com/aliceblackrose/kagi"

pattern, err := kagi.Parse("moderation.*")
if err != nil {
    return err
}
allowed := pattern.Match("moderation.ban") // true
```

Nodes are case-sensitive, lowercase ASCII segments separated by dots. Segments permit letters, digits, underscores and hyphens. Only a final whole-segment wildcard or the global pattern `*` is supported. A wildcard matches descendants, not the parent itself. Invalid inputs and wildcard requests never match.

Matching is syntactic, **not authorization**: the caller must establish that a grant is trusted. In particular, an application wildcard must not be used as proof of native Discord privileges.

## Discord codec

```go
import "github.com/aliceblackrose/kagi/adapter/discord"

mask, err := discord.ParseMask("2054")
if err != nil {
    return err
}
nodes, unknown := discord.Decode(mask)
// [discord.member.kick discord.member.ban discord.message.send]

encoded, err := discord.Encode(nodes...)
if err != nil {
    return err
}
original := encoded | unknown // lossless round trip
allowed := discord.Has(mask, discord.BanMembers)
```

The catalog covers the 52 flags in the [Discord permission reference](https://docs.discord.com/developers/topics/permissions), through bit 52 (bit 47 is unassigned in the table). Unknown bits are returned separately and never become grants. Encoding rejects custom nodes, wildcard patterns and unknown native names. Duplicate nodes are harmless. Masks are unsigned 64-bit integers for compatibility with Kitsune; larger decimal values are rejected instead of truncated.

**Raw vs. effective permissions:** this codec does not expand Administrator, calculate guild roles, resolve channel overwrites, enforce role hierarchy, handle timeouts or check bot permissions. Pass a trusted effective mask from the platform when appropriate. A raw mask alone does not prove a Discord operation is allowed. Keep native Discord permissions separate from application grants.

## Layout

- Root package: node syntax, validation and matching.
- `adapter/discord`: native flag catalog, bidirectional conversion and decimal serialization.

## Development

```sh
go fmt ./...
go vet ./...
go test -race ./...
go test -fuzz=FuzzRoundTrip -fuzztime=10s ./adapter/discord
```

## Roadmap

- Explicit allow/deny grants, scopes, composable providers and deterministic decisions.
- In-memory provider and authorization explanations.
- Optional integration with Kitsune's command authorization interface.

The API is experimental. See the existing LICENSE for licensing terms.
