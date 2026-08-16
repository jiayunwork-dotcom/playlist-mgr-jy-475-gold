package merge

import (
	"reflect"
	"testing"

	"playlist-mgr/internal/m3u"
)

func tr(path, title string) m3u.Track {
	return m3u.Track{Duration: 100, Artist: "X", Title: title, Path: path}
}

func paths(ts []m3u.Track) []string {
	var out []string
	for _, t := range ts {
		out = append(out, t.Path)
	}
	return out
}

func TestDedupeKeepsFirst(t *testing.T) {
	in := []m3u.Track{tr("p1", "T1"), tr("p2", "T2"), tr("p1", "T1-dup"), tr("p3", "T3")}
	got := Dedupe(in)
	if !reflect.DeepEqual(paths(got), []string{"p1", "p2", "p3"}) {
		t.Fatalf("paths = %v", paths(got))
	}
	if got[0].Title != "T1" {
		t.Fatalf("kept title = %q, want first occurrence", got[0].Title)
	}
}

func TestThreeWay(t *testing.T) {
	base := []m3u.Track{
		tr("p1", "T1"), tr("p2", "T2"), tr("p3", "T3"), tr("p4", "T4"),
		tr("p5", "T5"), tr("p6", "T6"), tr("p9", "T9"),
	}
	a := []m3u.Track{
		tr("p1", "T1"), tr("p3", "T3"), tr("p5", "T5-a"), tr("p6", "T6-a"),
		tr("p7", "T7"), tr("p8", "T8"),
	}
	b := []m3u.Track{
		tr("p1", "T1"), tr("p2", "T2"), tr("p4", "T4-b"), tr("p5", "T5"),
		tr("p6", "T6-b"), tr("p8", "T8"),
	}
	out, conflicts := ThreeWay(base, a, b)

	wantPaths := []string{"p1", "p4", "p5", "p6", "p9", "p7", "p8"}
	if !reflect.DeepEqual(paths(out), wantPaths) {
		t.Fatalf("paths = %v, want %v", paths(out), wantPaths)
	}
	byPath := map[string]m3u.Track{}
	for _, t := range out {
		byPath[t.Path] = t
	}
	if byPath["p5"].Title != "T5-a" {
		t.Fatalf("p5 title = %q, want a-side edit applied", byPath["p5"].Title)
	}
	if byPath["p4"].Title != "T4" || byPath["p6"].Title != "T6" {
		t.Fatalf("conflicted tracks should keep base version, got p4=%q p6=%q", byPath["p4"].Title, byPath["p6"].Title)
	}
	wantConflicts := []Conflict{
		{Path: "p4", InA: false, InB: true},  // a 删、b 改
		{Path: "p6", InA: true, InB: true},   // 两边改成不同标题
		{Path: "p9", InA: false, InB: false}, // 两边都删
	}
	if !reflect.DeepEqual(conflicts, wantConflicts) {
		t.Fatalf("conflicts = %+v, want %+v", conflicts, wantConflicts)
	}
}
