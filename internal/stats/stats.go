package stats

import (
	"fmt"
	"math/rand"
	"sort"

	"playlist-mgr/internal/m3u"
)

// ArtistStat 是单个艺人的曲目统计。
type ArtistStat struct {
	Artist   string
	Count    int
	TotalSec float64
}

// ArtistCounts 按艺人聚合曲目数与总时长，Count 降序稳定排序。
func ArtistCounts(ts []m3u.Track) []ArtistStat {
	var res []ArtistStat
	pos := make(map[string]int)
	for _, t := range ts {
		if i, ok := pos[t.Artist]; ok {
			res[i].Count++
			res[i].TotalSec += t.Duration
		} else {
			pos[t.Artist] = len(res)
			res = append(res, ArtistStat{Artist: t.Artist, Count: 1, TotalSec: t.Duration})
		}
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].Count > res[j].Count })
	return res
}

// Shuffle 返回以固定 seed 洗牌后的副本，不修改入参；seed<0 时保持原序。
func Shuffle(ts []m3u.Track, seed int64) []m3u.Track {
	out := make([]m3u.Track, len(ts))
	copy(out, ts)
	if seed < 0 {
		return out
	}
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// Extremes 返回时长最短与最长的曲目；空列表返回错误。
func Extremes(ts []m3u.Track) (shortest, longest m3u.Track, err error) {
	if len(ts) == 0 {
		return m3u.Track{}, m3u.Track{}, fmt.Errorf("extremes of empty playlist")
	}
	shortest, longest = ts[0], ts[0]
	for _, t := range ts[1:] {
		if t.Duration < shortest.Duration {
			shortest = t
		}
		if t.Duration > longest.Duration {
			longest = t
		}
	}
	return shortest, longest, nil
}
