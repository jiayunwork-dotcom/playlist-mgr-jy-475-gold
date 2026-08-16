# playlist-mgr

播放列表管理与协作合并 CLI（Go 标准库实现，无第三方依赖）。

解析 M3U/M3U8 播放列表（`#EXTM3U` 头 + `#EXTINF:duration,Artist - Title` 行 + 路径行），
支持去重、三方合并（base + 两个变体）、统计与确定性 shuffle。

## 构建

```sh
go build -o playlist-mgr .
```

## 子命令

```sh
playlist-mgr stats <file>                                  # 总时长 / 歌手计数 / 最短最长
playlist-mgr dedupe <in> -o <out>                          # 按 Path 去重保序
playlist-mgr merge <base> <a> <b> -o <out>                 # 三方合并，冲突输出到 stderr
playlist-mgr shuffle <in> -o <out> -seed 42                # 固定 seed 洗牌
```

- 无子命令 / 未知子命令：打印 usage 并以退出码 2 结束
- 文件不存在、格式错误（缺 `#EXTM3U` 头、EXTINF 缺 duration 或逗号、EXTINF 后无路径行、空文件）：以退出码 1 结束

## 示例

`example/` 下提供 `base.m3u8`（6 曲）、`alice.m3u8`（+2 删 1）、`bob.m3u8`（+2 删另一首并改一首标题，
与 Alice 的删除形成 1 个冲突）：

```sh
./playlist-mgr merge example/base.m3u8 example/alice.m3u8 example/bob.m3u8 -o /tmp/merged.m3u8
```

## 测试

```sh
go test ./...
```

License: MIT（见 LICENSE）。
