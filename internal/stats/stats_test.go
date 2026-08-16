package stats

import (
	"reflect"
	"testing"

	"playlist-mgr/internal/m3u"
)

func track(artist string, dur float64) m3u.Track {
	return m3u.Track{Duration: dur, Artist: artist, Title: "T", Path: artist}
}

func TestArtistCountsOrder(t *testing.T) {
	ts := []m3u.Track{
		track("Zed", 10), track("Al", 10), track("Bob", 10),
		track("Al", 20), track("Zed", 30), track("Al", 40),
	}
	got := ArtistCounts(ts)
	want := []ArtistStat{
		{Artist: "Al", Count: 3, TotalSec: 70},
		{Artist: "Zed", Count: 2, TotalSec: 40},
		{Artist: "Bob", Count: 1, TotalSec: 10},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestShuffleDeterministic(t *testing.T) {
	ts := []m3u.Track{
		{Path: "a"}, {Path: "b"}, {Path: "c"}, {Path: "d"},
		{Path: "e"}, {Path: "f"}, {Path: "g"}, {Path: "h"},
	}
	orig := append([]m3u.Track(nil), ts...)

	s1 := Shuffle(ts, 42)
	s2 := Shuffle(ts, 42)
	if !reflect.DeepEqual(s1, s2) {
		t.Fatalf("same seed produced different orders: %v vs %v", s1, s2)
	}
	if !reflect.DeepEqual(ts, orig) {
		t.Fatalf("input slice was modified: %v", ts)
	}
	if reflect.DeepEqual(s1, orig) && len(ts) > 1 {
		t.Logf("warning: shuffle output equals input order")
	}
	neg := Shuffle(ts, -1)
	if !reflect.DeepEqual(neg, orig) {
		t.Fatalf("negative seed should keep original order, got %v", neg)
	}
}

func TestExtremes(t *testing.T) {
	short, long, err := Extremes([]m3u.Track{
		{Path: "a", Duration: 100}, {Path: "b", Duration: 30}, {Path: "c", Duration: 250},
	})
	if err != nil || short.Path != "b" || long.Path != "c" {
		t.Fatalf("got (%s, %s, %v)", short.Path, long.Path, err)
	}
	if _, _, err := Extremes(nil); err == nil {
		t.Fatal("expected error for empty playlist")
	}
}
