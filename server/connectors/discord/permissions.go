package discord

import (
	"strconv"
	"time"
)

// Discord's permission bits that decide whether someone can post in a channel.
const (
	permAdministrator uint64 = 1 << 3
	permViewChannel   uint64 = 1 << 10
	permSendMessages  uint64 = 1 << 11
)

// guildView is what is needed of a guild to compute permissions in it.
type guildView struct {
	ID      string
	OwnerID string
	Roles   map[string]uint64 // by role id; the @everyone role has the guild's id
}

func bits(s string) uint64 {
	n, _ := strconv.ParseUint(s, 10, 64) // an empty or odd value is no permission
	return n
}

// canWrite reports whether a member can see ch and send a message in it, by the
// order Discord documents: the guild's owner and administrators can do anything;
// otherwise the roles' permissions, then the channel's overwrites for @everyone,
// for the member's roles together, and for the member.
func canWrite(g guildView, ch channel, userID string, m member, now time.Time) bool {
	if m.TimedOutUntil != nil && m.TimedOutUntil.After(now) {
		return false // a member in timeout cannot send
	}
	if userID == g.OwnerID {
		return true
	}
	perms := g.Roles[g.ID] // @everyone
	for _, r := range m.Roles {
		perms |= g.Roles[r]
	}
	if perms&permAdministrator != 0 {
		return true
	}

	var roleAllow, roleDeny uint64
	var everyone, own *overwrite
	for i := range ch.Overwrites {
		o := &ch.Overwrites[i]
		switch {
		case o.Type == 0 && o.ID == g.ID:
			everyone = o
		case o.Type == 0 && has(m.Roles, o.ID):
			roleAllow |= bits(o.Allow)
			roleDeny |= bits(o.Deny)
		case o.Type == 1 && o.ID == userID:
			own = o
		}
	}
	if everyone != nil {
		perms = perms&^bits(everyone.Deny) | bits(everyone.Allow)
	}
	perms = perms&^roleDeny | roleAllow
	if own != nil {
		perms = perms&^bits(own.Deny) | bits(own.Allow)
	}
	return perms&permViewChannel != 0 && perms&permSendMessages != 0
}

func has(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
