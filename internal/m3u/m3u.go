package m3u

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Track 表示播放列表中的一首曲目。
type Track struct {
	Duration float64
	Artist   string
	Title    string
	Path     string
}

// Parse 解析 M3U/M3U8 文件，容忍 UTF-8 BOM 与 CRLF 行尾。
func Parse(path string) ([]Track, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := strings.TrimPrefix(string(data), "\ufeff")
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("empty playlist: %s", path)
	}

	var tracks []Track
	headerSeen := false
	pending := false
	var cur Track

	for _, raw := range strings.Split(s, "\n") {
		line := strings.TrimRight(raw, "\r")
		if line == "" {
			continue
		}
		if !headerSeen {
			if strings.HasPrefix(line, "#EXTM3U") {
				headerSeen = true
				continue
			}
			return nil, fmt.Errorf("missing #EXTM3U")
		}
		if strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "#EXTINF:") {
				body := strings.TrimPrefix(line, "#EXTINF:")
				comma := strings.Index(body, ",")
				if comma < 0 {
					return nil, fmt.Errorf("invalid #EXTINF (missing comma): %q", line)
				}
				d, ferr := strconv.ParseFloat(strings.TrimSpace(body[:comma]), 64)
				if ferr != nil {
					return nil, fmt.Errorf("invalid #EXTINF duration: %q", line)
				}
				cur = Track{Duration: d}
				cur.Artist, cur.Title = splitArtistTitle(body[comma+1:])
				pending = true
			}
			// 其他 # 注释行忽略
			continue
		}
		if !pending {
			return nil, fmt.Errorf("path without #EXTINF: %q", line)
		}
		cur.Path = line
		tracks = append(tracks, cur)
		pending = false
	}
	if pending {
		return nil, fmt.Errorf("missing path after #EXTINF")
	}
	return tracks, nil
}

// splitArtistTitle 按 " - " 拆分艺人名与标题；无分隔符时整段作为标题。
func splitArtistTitle(s string) (artist, title string) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, " - "); i >= 0 {
		return s[:i], s[i+3:]
	}
	return "", s
}

// Serialize 输出标准 M3U8 文本。
func Serialize(ts []Track) string {
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, t := range ts {
		fmt.Fprintf(&b, "#EXTINF:%s,%s - %s\n%s\n",
			strconv.FormatFloat(t.Duration, 'f', -1, 64), t.Artist, t.Title, t.Path)
	}
	return b.String()
}

// TotalDuration 返回所有曲目时长之和。
func TotalDuration(ts []Track) float64 {
	var total float64
	for _, t := range ts {
		total += t.Duration
	}
	return total
}
