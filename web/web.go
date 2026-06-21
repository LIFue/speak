// Package web 内嵌前端构建产物，使后端二进制可独立分发。
//
// 产物由 frontend 目录下的 Vite 构建生成（见 Makefile / README）：
//
//	cd frontend && npm run build   # 输出到 web/dist
//
// web/dist 目录始终存在（至少含占位 index.html），保证未构建前端时
// go build 仍可编译。
package web

import (
	"embed"
	"io/fs"
)

// dist 内嵌 web/dist 下的全部文件。
//
//go:embed all:dist
var dist embed.FS

// DistFS 返回内嵌前端构建产物的文件系统视图，根目录对应 web/dist。
func DistFS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		// 仅在 //go:embed 路径写错时发生，属编程错误。
		panic(err)
	}
	return sub
}
