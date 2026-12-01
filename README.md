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

## Discord permissions without bitfields

Use permission names throughout your application. Kagi converts the set to the
representation required by Discord, DiscordGo, JSON or an OAuth installation URL.

```go
import "github.com/aliceblackrose/kagi/adapter/discord"

permissions := discord.MustPermissions(
    discord.ViewChannel,
    discord.SendMessages,
    discord.ManageMessages,
)

permissions.Has(discord.SendMessages) // true
permissions.HasAll(discord.ViewChannel, discord.SendMessages)
nodes := permissions.Nodes()

// From a trusted DiscordGo member or role:
received, err := discord.FromDiscordGo(member.Permissions)

// For DiscordGo role creation/editing:
rolePermissions, err := permissions.DiscordGoPtr()

// For slash-command registration:
defaults, err := discord.DefaultMemberPermissions(discord.ManageMessages)

// OAuth bot invite URL:
invite, err := permissions.InviteURL(applicationID)
```

Use `NewPermissions` rather than `MustPermissions` for dynamic or untrusted node
names. Handle errors from the conversion helpers. `Permissions` automatically
marshals to and unmarshals from Discord's quoted decimal permission strings.
`With` and `Without` return new sets without modifying the original.
`Union` and `Intersection` also preserve unknown incoming flags where applicable.
Native nodes are untyped string constants, usable directly with both Kagi and
Kitsune's `.RequiresNodes(discord.BanMembers, "moderation.ban")` method. Code
that relied on inferred constant type `kagi.Node` should explicitly declare
that type, e.g. `var node kagi.Node = discord.BanMembers`.

`DefaultMemberPermissions()` with no nodes returns a non-nil zero pointer;
leave the DiscordGo field nil when no native default restriction is intended.
These defaults are not a replacement for runtime authorization. To check
trusted effective permissions with Kagi's authorizer, use
`NewEffectivePermissionsFromSet(subject.ID, scope, received)`.

For configuration supplied as strings, use `PermissionsFromNames(names...)`.
For Kitsune, use `permissions.Names()` to expand a set into
`.RequiresNodes(permissions.Names()...)`. For trusted DiscordGo interaction
evidence, `NewEffectivePermissionsFromDiscordGo(userID, scope, member.Permissions)`
binds the SDK field directly without casts.

Channel overwrite construction also uses named permissions:

```go
overwrite, err := discord.NewOverwrite(
    discord.MustPermissions(discord.ViewChannel, discord.SendMessages),
    discord.MustPermissions(discord.ManageMessages),
)
if err != nil {
    return err
}
allow, deny, err := overwrite.DiscordGo()
// Pass allow and deny to DiscordGo's ChannelPermissionSet after checking err.
```

An overlapping allow/deny set is rejected. The library converts the fields,
not the Discord network request itself.

## Low-level Discord codec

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

## Authorization engine

The engine evaluates application-specific permission nodes from composable providers. Native Discord permission checks remain a separate trust domain; the Discord authorizer can combine both in one request.

```go
import (
    "context"
    "github.com/aliceblackrose/kagi"
    "github.com/aliceblackrose/kagi/provider/memory"
)

store := memory.New()
if err := store.SetUser("discord", "user-id",
    kagi.Grant{Node: "moderation.*", Effect: kagi.Allow},
    kagi.Grant{Node: "moderation.ban", Effect: kagi.Deny},
); err != nil {
    return err
}

engine := kagi.New(store)
subject := kagi.Subject{ID: "user-id"}
scope := kagi.Scope{Platform: "discord", GuildID: "guild-id"}
decision, err := engine.Check(context.Background(), subject, scope, "moderation.ban")
// decision.Allowed == false; decision.Effect == kagi.Deny
```

### Resolution policy

1. The most specific applicable scope wins: channel, guild, platform, global.
2. Within a scope, an exact node beats wildcard patterns.
3. The longest matching wildcard prefix wins.
4. Deny wins equally specific conflicts, independent of provider order.
5. No matching grant means deny. Unset is a decision state, not a stored grant.

This means a narrower scoped allow can override a broader deny; a deny is not an absolute veto across all scopes. Provider order breaks identical ties for explanation only. Use concrete permission nodes for requests. The reserved `discord` namespace is never authorized by application grants, including global wildcards. Check trusted native masks separately; neither Discord administrator nor application grants imply the other's permissions.

`CheckAll`, `HasAll`, and `HasAny` resolve each provider once per batch. Empty all/any requests are true/false respectively after validation. Invalid grants, invalid requests, provider errors, and cancellation fail closed. Providers should be concurrency-safe and honor context cancellation. A batch does not guarantee a transaction across providers.

### In-memory provider

`memory.Store` supports atomic replacement/removal of user and role grants with `SetUser(platform, id, grants...)` and `SetRole(platform, guild, id, grants...)`. An empty grant list deletes the assignment. Role memberships are supplied by the caller through trusted `Subject.Roles`; role grants cannot escape their guild and user grants cannot escape their platform. Assignment scope raises the minimum effective scope of a stored grant. The store is concurrency-safe and does not persist data.

Scopes use a platform/guild/channel hierarchy; a channel scope requires a guild. Direct-message checks currently use platform scope. An authenticated subject and a platform are required for requests. The caller is responsible for authenticating the subject, supplying trusted role membership, and enforcing Discord's native permission checks.

## Combined Discord authorization

Use `discord.Authorizer` when a command needs both native Discord permissions
and application-specific permissions. It consumes an already-effective member
permission mask supplied by a trusted caller; it never grants native permissions
from application providers.

```go
import "github.com/aliceblackrose/kagi/adapter/discord"

// subject, scope and engine are created as in the authorization example.
// scope must be a Discord guild/channel scope; effectiveMask comes from the
// authenticated Discord member interaction, NOT the bot's app permissions.
native, err := discord.NewEffectivePermissions(subject.ID, scope, effectiveMask)
if err != nil {
    return err
}
request := discord.Request{
    Subject: subject,
    Scope:   scope,
    Native:  &native,
}
auth := discord.NewAuthorizer(engine)
allowed, err := auth.HasAll(ctx, request, discord.BanMembers, "moderation.ban")
```

The authorizer supports `Check`, `CheckAll`, `Has`, `HasAll`, and `HasAny`.
Native evidence is bound to the subject and exact scope. A mismatch fails closed.
A missing mask is not the same as a zero mask: missing evidence is denied with
`NativeUnavailable`, an absent known bit with `NativeDenied`, and an unknown
node with `NativeUnknown`. Native decisions do not have a matched application
grant or provider index. Native-only requests do not resolve application providers.
Mixed requests fail closed on any application provider error, including HasAny.

The adapter does not expand Administrator, compute channel overwrites, check role
hierarchy, or authenticate the supplied evidence. The caller must supply a trusted
effective mask for the correct subject and scope, and enforce other Discord
constraints (including bot permissions and target-role hierarchy) separately.
Never build evidence from untrusted user input. DMs have no guild member mask;
use nil Native and platform scope for those requests.

## Persistent storage

```go
import "github.com/aliceblackrose/kagi/provider/jsonfile"

store, err := jsonfile.Open("permissions.json")
if err != nil {
    return err
}
engine := kagi.New(store)
```

The file provider implements the same SetUser/SetRole and Resolve contract as
the memory provider. It loads a versioned JSON snapshot, rejects malformed or
unsupported files, validates changes before writing, flushes a temporary file
and replaces the destination before publishing a new reader snapshot. A missing
file starts empty. Keep a single open writer per trusted path, create its parent
directory first, and back up the file. External edits, multi-process locking and
live reload are unsupported. Rename is atomic on typical local Unix filesystems;
non-Unix systems may not guarantee atomic replacement. Directory fsync and
power-loss durability are not guaranteed. Grant effects are numeric (1 allow,
2 deny); do not edit files while the store is open.

## Command framework integration

`discord.Authorizer.AuthorizeDiscord` exposes a primitive-typed method for
command frameworks without importing their packages. It accepts trusted user,
guild, channel, role IDs and a nullable effective mask, plus required node
strings. It requires every node. The optional mask distinguishes a missing
member from a member with zero permissions.

## Layout

- Root package: nodes, grants, scopes, provider interface and authorization engine.
- `provider/memory`: concurrent in-memory user and guild-role grants.
- `provider/jsonfile`: persistent single-writer JSON snapshots.
- `adapter/discord`: native flag catalog, conversion, decimal serialization and mixed authorization.

## Development

```sh
go fmt ./...
go vet ./...
go test -race ./...
go test -fuzz=FuzzRoundTrip -fuzztime=10s ./adapter/discord
go test -fuzz=FuzzAuthorizationBoundary -fuzztime=10s .
go test -bench=. -benchmem ./...
```

## Roadmap

- Optional database providers and stronger durability guarantees.
- Optional Discord effective-permission calculation (separate from the codec and bridge).
- Optional integration with Kitsune's command authorization interface.

The API is experimental. Before v1, verify cross-platform durability and the combined Kitsune embedding integration, review security assumptions, and establish semantic-version compatibility policy. See the existing LICENSE for licensing terms.
