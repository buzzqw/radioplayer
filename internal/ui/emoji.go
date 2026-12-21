package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// emojiASCII maps emoji and decorative symbols to short ASCII tokens. Tokens
// are padded/truncated to the original display width so that box borders and
// column alignment remain intact when --no-emoji is used.
var emojiASCII = map[rune]string{
	'ℹ': "i",
	'⏱': "T",
	'⏸': "||",
	'⏹': "[]",
	'♫': "~",
	'⚠': "!!",
	'⚡': "!!",
	'✅': "OK",
	'✏': "Ed",
	'✓': "v",
	'✨': "**",
	'❌': "XX",
	'➕': "++",
	'⬆': "^^",
	'▶': ">",
	'▸': ">",
	'●': "o",
	'◐': "~",
	'★': "*",
	'☆': "-",
	'×': "x",
	'▏': "|",
	'🌐': "WW",
	'🎤': "Ar",
	'🎧': "EQ",
	'🎮': "Cc",
	'🎼': "Sg",
	'👂': "Er",
	'💡': "??",
	'💤': "ZZ",
	'💬': ">>",
	'📁': "[]",
	'📂': "[]",
	'📋': "[]",
	'📜': "Hi",
	'📝': "NT",
	'📡': "AN",
	'📦': "[]",
	'📻': "Rd",
	'🔄': "()",
	'🔇': "M-",
	'🔈': "Au",
	'🔊': "Vo",
	'🔍': "??",
	'🔔': "(*",
	'🔕': "(-",
	'🔢': "#:",
	'🔤': "AZ",
	'🕒': "Tm",
}

func stripEmoji(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		token, ok := emojiASCII[r]
		if !ok {
			b.WriteRune(r)
			continue
		}
		seq := string(r)
		if i+1 < len(runes) && runes[i+1] == 0xFE0F {
			seq += string(runes[i+1])
			i++
		}
		w := ansi.StringWidth(seq)
		tw := lipgloss.Width(token)
		if tw > w {
			token = ansi.Truncate(token, w, "")
		} else if tw < w {
			token += strings.Repeat(" ", w-tw)
		}
		b.WriteString(token)
	}
	return b.String()
}
