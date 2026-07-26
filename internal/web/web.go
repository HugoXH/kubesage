// Package web 内嵌 KubeSage 的 Web UI 资源（HTML + 静态文件）。
//
// 用 //go:embed 把 assets 目录打进二进制，实现「单二进制即可启动完整服务 + UI」，
// 无需外部文件、不依赖 CDN（云原生工具常运行在受限网络）。
//
// 路由由 internal/api/server.go 消费：
//   - GET /            → IndexHTML()
//   - GET /static/*    → AssetsFS() 下的文件
package web

import (
	"embed"
	"io/fs"
)

// indexHTML 是首页 HTML，编译时内嵌。
//
//go:embed assets/index.html
var indexHTML []byte

// assets 是整个 assets 目录（含 index.html 和 marked.min.js）。
//
//go:embed assets
var assets embed.FS

// IndexHTML 返回首页 HTML 字节。
func IndexHTML() []byte {
	return indexHTML
}

// AssetsFS 返回用于 http.FileServer / gin.StaticFS 的文件系统。
// 子树从 assets/ 下展开，使 URL /static/marked.min.js 对应 assets/marked.min.js。
func AssetsFS() fs.FS {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		// fs.Sub 仅在 path 不存在时出错；assets 是编译期内嵌，不会发生。
		panic(err)
	}
	return sub
}
