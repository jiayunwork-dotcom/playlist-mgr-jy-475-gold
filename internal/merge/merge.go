package merge

import "playlist-mgr/internal/m3u"

// Conflict 表示三方合并中需要人工裁决的曲目。
type Conflict struct {
	Path string
	InA  bool
	InB  bool
}

// Dedupe 按 Path 去重，保留首个出现的曲目并维持原顺序。
func Dedupe(ts []m3u.Track) []m3u.Track {
	seen := make(map[string]bool, len(ts))
	out := make([]m3u.Track, 0, len(ts))
	for _, t := range ts {
		if seen[t.Path] {
			continue
		}
		seen[t.Path] = true
		out = append(out, t)
	}
	return out
}

// Unique 是 Dedupe 的别名辅助函数。
func Unique(ts []m3u.Track) []m3u.Track {
	return Dedupe(ts)
}

func indexByPath(ts []m3u.Track) map[string]m3u.Track {
	m := make(map[string]m3u.Track, len(ts))
	for _, t := range ts {
		if _, ok := m[t.Path]; !ok {
			m[t.Path] = t
		}
	}
	return m
}

func titleChanged(base, other m3u.Track) bool {
	return base.Title != other.Title
}

// ThreeWay 以 base 为基准合并变体 a 与 b：
//   - 单边删除的曲目被移除；单边改标题的修改被应用
//   - 两边都删、两边改出不同标题、一边删一边改 → 报冲突并保留 base 版本
//   - a/b 各自新增的曲目按 a 先 b 后追加（重复路径只加一次）
func ThreeWay(base, a, b []m3u.Track) ([]m3u.Track, []Conflict) {
	baseIdx := indexByPath(base)
	aIdx := indexByPath(a)
	bIdx := indexByPath(b)

	var out []m3u.Track
	var conflicts []Conflict

	for _, t := range base {
		at, inA := aIdx[t.Path]
		bt, inB := bIdx[t.Path]
		switch {
		case !inA && !inB:
			// 两边都删：既不记冲突也不保留
		case !inA && inB:
			if titleChanged(t, bt) {
				// a 删除、b 改标题：报冲突并保留 base 版本
				conflicts = append(conflicts, Conflict{Path: t.Path, InB: true})
				out = append(out, t)
			}
			// 仅 a 删除：丢弃
		case inA && !inB:
			if titleChanged(t, at) {
				// b 删除、a 改标题：报冲突并保留 base 版本
				conflicts = append(conflicts, Conflict{Path: t.Path, InA: true})
				out = append(out, t)
			}
			// 仅 b 删除：丢弃
		default:
			aMod := titleChanged(t, at)
			bMod := titleChanged(t, bt)
			switch {
			case aMod && bMod && at.Title != bt.Title:
				// 两边改成不同标题：报冲突并保留 base 版本
				conflicts = append(conflicts, Conflict{Path: t.Path, InA: true, InB: true})
				out = append(out, t)
			case aMod:
				out = append(out, at)
			case bMod:
				out = append(out, bt)
			default:
				out = append(out, t)
			}
		}
	}

	seen := make(map[string]bool, len(out))
	for _, t := range out {
		seen[t.Path] = true
	}
	for _, t := range a {
		if _, inBase := baseIdx[t.Path]; inBase || seen[t.Path] {
			continue
		}
		seen[t.Path] = true
		out = append(out, t)
	}
	for _, t := range b {
		if _, inBase := baseIdx[t.Path]; inBase || seen[t.Path] {
			continue
		}
		seen[t.Path] = true
		out = append(out, t)
	}
	return out, conflicts
}
