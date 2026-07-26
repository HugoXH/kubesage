// Package version 暴露 KubeSage 的构建版本信息。
//
// 这些常量在骨架阶段是静态的；后续可由构建脚本通过 -ldflags 注入。
// 例如：
//
//	go build -ldflags "-X github.com/HugoXH/kubesage/pkg/version.Version=v0.1.0" ./cmd/kubesage
package version

import "runtime"

// Version 是当前发布版本。骨架阶段用 -dev 后缀表明尚未发版。
const Version = "0.1.0-dev"

// BuildTime 是构建时间，"unknown" 表示未知（构建时注入）。
const BuildTime = "unknown"

// GoVersion 是编译用的 Go 版本（运行时取，无需注入）。
func GoVersion() string {
	return runtime.Version()
}
