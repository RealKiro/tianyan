// Package version holds build metadata shared by the native GUI, the CLI and
// the release pipeline.
//
// Version and Channel are injected at link time:
//
//	go build -ldflags "-X tianyan/internal/version.Version=v1.2.3 \
//	                    -X tianyan/internal/version.Channel=beta"
//
// Channel drives how a build is labelled and published:
//
//	alpha  — 预览版，缺陷最少（主流程已内部回归，接近发布）
//	beta   — 测试版（默认），缺陷多于预览版（改动激进、仍在打磨）
//	stable — 正式版，通过实机验证后发布
//
// 注意：这里的成熟度顺序是 预览版 > 测试版，与业界惯例相反，不要按字母顺序理解。
package version

import "strings"

// Injected by the build (see package doc). Defaults describe a local build.
var (
	Version   = "dev"
	Channel   = "beta"
	Commit    = ""
	BuildTime = ""
)

// Normalize maps free-form channel spellings onto the three supported values.
func Normalize(c string) string {
	switch strings.ToLower(strings.TrimSpace(c)) {
	case "alpha", "a", "preview", "预览版":
		return "alpha"
	case "stable", "release", "formal", "正式版":
		return "stable"
	default:
		return "beta"
	}
}

// ChannelLabel returns the Chinese display name of the current channel.
func ChannelLabel() string { return ChannelLabelOf(Channel) }

// ChannelLabelOf returns the Chinese display name for a channel value.
func ChannelLabelOf(c string) string {
	switch Normalize(c) {
	case "alpha":
		return "Alpha 预览版"
	case "stable":
		return "正式版"
	default:
		return "Beta 测试版"
	}
}

// Prerelease reports whether the channel should be published as a GitHub
// prerelease (alpha and beta are both pre-release until實機 verified).
func Prerelease() bool { return Normalize(Channel) != "stable" }

// Display returns the short label shown in the window title bar,
// e.g. "v1.0.0 · Beta 测试版".
func Display() string {
	v := Version
	if v == "" {
		v = "dev"
	}
	return v + " · " + ChannelLabel()
}

// Name returns a release title, e.g. "天眼电子教室 v1.0.0 Beta 测试版".
func Name() string { return "天眼电子教室 " + Display() }
