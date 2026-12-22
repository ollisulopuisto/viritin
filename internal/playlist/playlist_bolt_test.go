package playlist

import (
	"strings"
	"testing"
)

func TestFirstStreamWithoutAllocatingForRemainingLines(t *testing.T) {
	const first = "http://example.test/first"
	body := "#EXTM3U\r\n\u2003file1 = " + first + "\t\r" + strings.Repeat("\nhttps://example.test/later", 2000)
	if got := FirstStream(body); got != first {
		t.Fatalf("got %q, want %q", got, first)
	}
	if got := testing.AllocsPerRun(20, func() { FirstStream(body) }); got != 0 {
		t.Fatalf("streaming line scan allocated %.0f times", got)
	}
}

func BenchmarkFirstStream(b *testing.B) {
	for _, tc := range []struct{ name, body string }{
		{"minimal", "#EXTM3U\nhttps://example.test/first\n"},
		{"eight-streams", "#EXTM3U\n" + strings.Repeat("#EXTINF:10,title\nhttps://example.test/stream\n", 8)},
		{"large-early", "#EXTM3U\nhttps://example.test/first\n" + strings.Repeat("#EXTINF:10,title\nhttps://example.test/later\n", 1000)},
		{"large-late", strings.Repeat("#EXTINF:10,title\n", 1000) + "https://example.test/first\n"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				FirstStream(tc.body)
			}
		})
	}
}
