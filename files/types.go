package files

import (
	"bytes"
	"cmp"
	"mime"
	"net/http"
	"strings"
	"unicode"
)

// inline maps the types a browser may open to their key extensions; everything else downloads.
// Public addresses contain the extension, and Cloudflare caches by it, so never change an entry.
var inline = map[string]string{
	"application/ogg": ".ogg",
	"audio/aiff":      ".aiff",
	"audio/basic":     ".au",
	"audio/flac":      ".flac",
	"audio/midi":      ".mid",
	"audio/mp4":       ".m4a",
	"audio/mpeg":      ".mp3",
	"audio/wave":      ".wav",
	"image/avif":      ".avif",
	"image/bmp":       ".bmp",
	"image/gif":       ".gif",
	"image/heic":      ".heic",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"image/x-icon":    ".ico",
	"video/avi":       ".avi",
	"video/mp4":       ".mp4",
	"video/quicktime": ".mov",
	"video/webm":      ".webm",
}

func extension(kind string) string { return cmp.Or(inline[kind], ".bin") }

// brands covers ISO media that http.DetectContentType misses.
var brands = map[string]string{
	"M4A ": "audio/mp4",
	"M4V ": "video/mp4",
	"avif": "image/avif",
	"avis": "image/avif",
	"heic": "image/heic",
	"heix": "image/heic",
	"iso5": "video/mp4",
	"iso6": "video/mp4",
	"isom": "video/mp4",
	"qt  ": "video/quicktime",
}

func detect(head []byte) string {
	if len(head) >= 12 && string(head[4:8]) == "ftyp" {
		if kind, ok := brands[string(head[8:12])]; ok {
			return kind
		}
	}
	switch {
	case bytes.HasPrefix(head, []byte("fLaC")):
		return "audio/flac"
	case len(head) > 1 && head[0] == 0xFF && head[1]&0xE6 == 0xE2: // An MP3 frame without an ID3 tag.
		return "audio/mpeg"
	}
	return http.DetectContentType(head)
}

// headers returns the Content-Type and Content-Disposition that are safe to send for f.
func (f File) headers() (kind, disposition string) {
	name := map[string]string{"filename": f.Name}
	if _, ok := inline[f.Type]; ok {
		return f.Type, mime.FormatMediaType("inline", name)
	}
	return "application/octet-stream", mime.FormatMediaType("attachment", name)
}

// clean keeps the end of a long name, which holds the extension.
func clean(name string) string {
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	name = strings.ToValidUTF8(name[max(0, len(name)-255):], "")
	name = strings.Join(strings.Fields(name), " ")
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	return cmp.Or(name, "file")
}
