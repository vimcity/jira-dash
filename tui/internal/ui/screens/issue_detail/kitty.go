package issue_detail

import (
	"encoding/base64"
	"os"
	"strings"
)

func isKittyTerminal() bool {
	term := strings.ToLower(os.Getenv("TERM"))
	return strings.Contains(term, "kitty") || os.Getenv("KITTY_WINDOW_ID") != ""
}

// renderKittyImage emits the Kitty graphics protocol transmission sequence.
// Chunks keep the escape sequence below typical terminal input limits.
func renderKittyImage(data []byte) string {
	encoded := base64.StdEncoding.EncodeToString(data)
	const chunkSize = 4096
	var out strings.Builder
	for start := 0; start < len(encoded); start += chunkSize {
		end := start + chunkSize
		if end > len(encoded) {
			end = len(encoded)
		}
		more := end < len(encoded)
		if start == 0 {
			out.WriteString("\x1b_Ga=T,f=100,m=")
		} else {
			out.WriteString("\x1b_Gm=")
		}
		if more {
			out.WriteString("1;")
		} else {
			out.WriteString("0;")
		}
		out.WriteString(encoded[start:end])
		out.WriteString("\x1b\\")
	}
	return out.String()
}
