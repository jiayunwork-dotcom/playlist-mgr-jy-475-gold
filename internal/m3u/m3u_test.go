package m3u

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseValid(t *testing.T) {
	p := writeFile(t, "ok.m3u8", "\ufeff#EXTM3U\r\n"+
		"#EXTINF:200,Alice - Alpha\r\nsongs/alpha.mp3\r\n"+
		"#EXTINF:3.5,Bob - Beta\r\nsongs/beta.mp3\r\n")
	ts, err := Parse(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []Track{
		{Duration: 200, Artist: "Alice", Title: "Alpha", Path: "songs/alpha.mp3"},
		{Duration: 3.5, Artist: "Bob", Title: "Beta", Path: "songs/beta.mp3"},
	}
	if !reflect.DeepEqual(ts, want) {
		t.Fatalf("got %+v, want %+v", ts, want)
	}
	if TotalDuration(ts) != 203.5 {
		t.Fatalf("TotalDuration = %v, want 203.5", TotalDuration(ts))
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"empty file":       "",
		"missing header":   "#EXTINF:10,A - B\nx.mp3\n",
		"missing comma":    "#EXTM3U\n#EXTINF:10 A - B\nx.mp3\n",
		"bad duration":     "#EXTM3U\n#EXTINF:abc,A - B\nx.mp3\n",
		"missing path":     "#EXTM3U\n#EXTINF:10,A - B\n",
		"path no extinf":   "#EXTM3U\nx.mp3\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			p := writeFile(t, "bad.m3u8", content)
			if _, err := Parse(p); err == nil {
				t.Fatalf("expected error for %s", name)
			}
		})
	}
}

func TestSerializeRoundtrip(t *testing.T) {
	in := []Track{
		{Duration: 200, Artist: "Alice", Title: "Alpha", Path: "a.mp3"},
		{Duration: 3.5, Artist: "Bob", Title: "Beta", Path: "b.mp3"},
	}
	p := writeFile(t, "rt.m3u8", Serialize(in))
	got, err := Parse(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("got %+v, want %+v", got, in)
	}
}
