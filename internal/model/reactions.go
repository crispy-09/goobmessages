package model

import (
	"unicode"
	"unicode/utf8"

	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"
)

// Reactions in Google Messages are a ReactionData each: a "unicode" string and a type. The common ones (LIKE,
// LOVE, ...) name an emoji; CUSTOM is any other emoji, and also a custom reaction (a sticker, a "photomoji", an
// Emotify one), for which "unicode" holds an id (a UUID) and customEmoji the picture's URIs. Those URIs are not
// attachment ids, so the media path (download by id and key) can't fetch them, and they are not fetched from
// anywhere else either: a custom reaction is shown as one neutral chip (Reaction.Custom) and never as its id.

// ConvertReactions turns the phone's reaction entries into chips: one per emoji, and all custom reactions together
// in one chip with Custom set and no Emoji. myID is the user's participant id in the conversation.
func ConvertReactions(entries []*gmproto.ReactionEntry, myID string) []Reaction {
	out := []Reaction{}
	custom := -1
	for _, r := range entries {
		ids := r.GetParticipantIDs()
		if len(ids) == 0 {
			continue
		}
		byMe := false
		for _, id := range ids {
			if myID != "" && id == myID {
				byMe = true
			}
		}
		emoji, ok := reactionEmoji(r.GetData())
		if !ok {
			if custom < 0 {
				custom = len(out)
				out = append(out, Reaction{Custom: true})
			}
			out[custom].Count += len(ids)
			out[custom].ByMe = out[custom].ByMe || byMe
			continue
		}
		out = append(out, Reaction{Emoji: emoji, Count: len(ids), ByMe: byMe})
	}
	return out
}

// reactionEmoji is the emoji a reaction shows, or false when it is a custom one (or carries anything that isn't an
// emoji).
func reactionEmoji(d *gmproto.ReactionData) (string, bool) {
	if d == nil || d.GetType() == gmproto.EmojiType_EMOTIFY || d.GetCustomEmoji() != nil {
		return "", false
	}
	e := d.GetUnicode()
	if e == "" {
		e = d.GetType().Unicode()
	}
	if !IsEmoji(e) {
		return "", false
	}
	return e, true
}

// IsEmoji reports whether s is one emoji (or a short run of them): pictographs and symbols with their joiners,
// variation selectors, skin tones, flags and keycaps, and nothing else. An id, a word or a long string is not.
func IsEmoji(s string) bool {
	if s == "" || len(s) > 64 || utf8.RuneCountInString(s) > 16 || !utf8.ValidString(s) {
		return false
	}
	keycap, picture := false, false
	for _, r := range s {
		switch {
		case r == 0x20E3:
			keycap = true
		case r == 0x200D, r == 0xFE0F, r == 0xFE0E, r >= 0xE0020 && r <= 0xE007F, r >= 0x1F3FB && r <= 0x1F3FF:
			// joiner, variation selectors, tag characters (subdivision flags), skin tones
		case r == '#' || r == '*' || (r >= '0' && r <= '9'):
			// only as the base of a keycap, checked below
		case unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r) || r >= 0x1F000 && r <= 0x1FAFF:
			picture = true
		default:
			return false
		}
	}
	if !picture && !keycap {
		return false
	}
	if !keycap {
		for _, r := range s {
			if r == '#' || r == '*' || (r >= '0' && r <= '9') {
				return false
			}
		}
	}
	return true
}
