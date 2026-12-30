// Package icons 包含由 Viva 官方图标编译器（viva icons）从原始 SVG 自动生成的矢量图标：
// - icons_gen.go：Lucide 通用界面图标（assets/icons/lucide/，ISC 协议）
// - codicons_gen.go：VS Code Codicons 替换图标（assets/icons/codicons/，MIT 协议）
//
// 重新生成方式（直接调用 Viva 模块缓存中的 CLI，避免向 go.mod 引入额外依赖）：
//
//	go -C "$(go list -m -f '{{.Dir}}' github.com/vivaui/viva)" run ./cmd/viva icons \
//		-pkg icons \
//		-license "$PWD/assets/icons/lucide/LICENSE" \
//		-o "$PWD/internal/icons/icons_gen.go" \
//		"$PWD/assets/icons/lucide"
//
//	go -C "$(go list -m -f '{{.Dir}}' github.com/vivaui/viva)" run ./cmd/viva icons \
//		-pkg icons \
//		-license "$PWD/assets/icons/codicons/LICENSE" \
//		-o "$PWD/internal/icons/codicons_gen.go" \
//		"$PWD/assets/icons/codicons"
package icons
