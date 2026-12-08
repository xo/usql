package capture

import (
	"fmt"
	"strings"
)

// transcriptVersion marks the golden file format. Raise it when the format
// changes, so that a stale golden file fails loudly.
const transcriptVersion = 1

// Escape renders b as printable text for a golden file.
//
// The escape byte becomes the two characters "\e", and other control bytes
// become "\xNN". Bytes above 0x7f pass through, so that UTF-8 text stays
// readable. A real newline follows every "\r" and "\n", which breaks the text
// into lines.
//
// Escape never writes an empty line, because every real newline it adds comes
// after an escape on the same line. A blank line can therefore end a block.
func Escape(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b) * 2)
	for _, c := range b {
		switch c {
		case 0x1b:
			sb.WriteString(`\e`)
		case '\\':
			sb.WriteString(`\\`)
		case '\t':
			sb.WriteString(`\t`)
		case '\r':
			sb.WriteString(`\r`)
			sb.WriteByte('\n')
		case '\n':
			sb.WriteString(`\n`)
			sb.WriteByte('\n')
		default:
			if c < 0x20 || c == 0x7f {
				fmt.Fprintf(&sb, `\x%02x`, c)
				continue
			}
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

// Encode renders the transcript as the text of a golden file.
//
// The layout names the session, then each exchange in order. A blank line ends
// every block, which is safe because Escape never writes an empty line.
func (t *Transcript) Encode() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# usql capture transcript v%d\n", transcriptVersion)
	fmt.Fprintf(&sb, "session: %s\n", t.Session)
	if t.About != "" {
		fmt.Fprintf(&sb, "about: %s\n", t.About)
	}
	fmt.Fprintf(&sb, "term: %s\n", t.Term)
	fmt.Fprintf(&sb, "size: %dx%d\n", t.Cols, t.Rows)
	for i, e := range t.Exchanges {
		fmt.Fprintf(&sb, "\n## step %d\n", i)
		writeBlock(&sb, "send", e.Send)
		writeBlock(&sb, "recv", e.Recv)
	}
	return sb.String()
}

// writeBlock writes one named block of escaped bytes, ended by a blank line.
func writeBlock(sb *strings.Builder, name string, b []byte) {
	sb.WriteString(name)
	sb.WriteString(":\n")
	if len(b) != 0 {
		s := Escape(b)
		sb.WriteString(s)
		if !strings.HasSuffix(s, "\n") {
			sb.WriteByte('\n')
		}
	}
	sb.WriteByte('\n')
}
