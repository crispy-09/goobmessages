package model

import (
	"testing"

	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"
)

func entry(d *gmproto.ReactionData, ids ...string) *gmproto.ReactionEntry {
	return &gmproto.ReactionEntry{Data: d, ParticipantIDs: ids}
}

// A custom reaction (a photomoji or sticker: CUSTOM with an id and picture URIs, or EMOTIFY) becomes one Custom
// chip with no text; its id never reaches the page.
func TestConvertReactionsCustom(t *testing.T) {
	const id = "b96bba76-2f60-47bc-9d0e-000000000000"
	custom := &gmproto.ReactionData{Unicode: id, Type: gmproto.EmojiType_CUSTOM, CustomEmoji: &gmproto.CustomEmojiData{
		Uuid: id, InnerData: &gmproto.CustomEmojiData_Inner{First: &gmproto.CustomEmojiData_Inner_ImageData{MimeType: "image/png", Uri: "content://x/1"}},
	}}
	got := ConvertReactions([]*gmproto.ReactionEntry{
		entry(gmproto.MakeReactionData("❤️"), "a", "me"),
		entry(custom, "b"),
		entry(&gmproto.ReactionData{Unicode: id, Type: gmproto.EmojiType_CUSTOM}, "me"), // id but no picture data
		entry(&gmproto.ReactionData{Type: gmproto.EmojiType_EMOTIFY}, "c"),
		entry(&gmproto.ReactionData{Type: gmproto.EmojiType_LIKE}, "d"), // the type alone names the emoji
		entry(gmproto.MakeReactionData("🎉"), "e"),                       // any other emoji is CUSTOM too, and stays an emoji
		entry(gmproto.MakeReactionData("👍")),                            // no one: dropped
	}, "me")
	want := []Reaction{
		{Emoji: "❤️", Count: 2, ByMe: true},
		{Custom: true, Count: 3, ByMe: true},
		{Emoji: "👍", Count: 1},
		{Emoji: "🎉", Count: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("chip %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestIsEmoji(t *testing.T) {
	for _, s := range []string{"❤️", "👍🏽", "👨‍👩‍👧", "🇳🇱", "1️⃣", "#️⃣", "©️", "🏴󠁧󠁢󠁳󠁣󠁴󠁿", "😂😂"} {
		if !IsEmoji(s) {
			t.Errorf("%q should be an emoji", s)
		}
	}
	for _, s := range []string{"", "b96bba76-2f60-47bc-9d0e-000000000000", ":custom:", "ok", "12", "a👍", "👍 ", "😂😂😂😂😂😂😂😂😂😂😂😂😂😂😂😂😂"} {
		if IsEmoji(s) {
			t.Errorf("%q should not be an emoji", s)
		}
	}
}
