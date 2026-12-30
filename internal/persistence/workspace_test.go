package persistence

import (
	"bytes"
	"strings"
	"testing"
)

func TestWorkspaceFoldersBuffersAssetsAndMigration(t *testing.T) {
	dir := t.TempDir()

	// 先写入旧版单文件，验证自动迁移
	legacy, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore 失败: %v", err)
	}
	if err := legacy.Save("∞∞∞markdown\n# 旧笔记内容", DefaultViewState()); err != nil {
		t.Fatalf("保存旧笔记失败: %v", err)
	}

	ws, err := NewWorkspaceStore(dir, "默认内容", true)
	if err != nil {
		t.Fatalf("NewWorkspaceStore 失败: %v", err)
	}
	active, ok := ws.ActiveBuffer()
	if !ok {
		t.Fatal("应存在激活缓冲区")
	}
	content, err := ws.LoadBufferContent(active.ID)
	if err != nil || !strings.Contains(content, "旧笔记内容") {
		t.Fatalf("未正确迁移旧版单文件: content=%q err=%v", content, err)
	}

	// 文件夹 CRUD
	folder, err := ws.CreateFolder("工作项目", "")
	if err != nil {
		t.Fatalf("CreateFolder 失败: %v", err)
	}
	if err := ws.RenameFolder(folder.ID, "后端开发"); err != nil {
		t.Fatalf("RenameFolder 失败: %v", err)
	}

	// 多缓冲区创建、移动、追加块
	buf2, err := ws.CreateBuffer("接口设计", folder.ID, "∞∞∞markdown\n# API")
	if err != nil {
		t.Fatalf("CreateBuffer 失败: %v", err)
	}
	if err := ws.AppendBlockToBuffer(buf2.ID, "∞∞∞json\n{\"ok\":true}"); err != nil {
		t.Fatalf("AppendBlockToBuffer 失败: %v", err)
	}
	got2, err := ws.LoadBufferContent(buf2.ID)
	if err != nil || !strings.Contains(got2, "∞∞∞json") {
		t.Fatalf("AppendBlockToBuffer 内容异常: %q err=%v", got2, err)
	}

	// 保存与读取图片资源（去重）
	imgBytes := []byte("fake-png-bytes-123456")
	rel1, err := ws.SaveAsset(imgBytes, "png")
	if err != nil {
		t.Fatalf("SaveAsset 失败: %v", err)
	}
	rel2, err := ws.SaveAsset(imgBytes, "png")
	if err != nil || rel1 != rel2 {
		t.Fatalf("SaveAsset 应按内容去重: rel1=%q rel2=%q err=%v", rel1, rel2, err)
	}
	readBack, err := ws.ReadAsset(rel1)
	if err != nil || !bytes.Equal(readBack, imgBytes) {
		t.Fatalf("ReadAsset 不一致: err=%v", err)
	}

	// 删除文件夹应将缓冲区移至根目录而不丢数据
	if err := ws.DeleteFolder(folder.ID); err != nil {
		t.Fatalf("DeleteFolder 失败: %v", err)
	}
	if ws.BufferByID(buf2.ID).FolderID != "" {
		t.Fatalf("删除文件夹后缓冲区应移回根目录: %+v", ws.BufferByID(buf2.ID))
	}

	// 重启后验证恢复
	ws2, err := NewWorkspaceStore(dir, "不会使用", false)
	if err != nil {
		t.Fatalf("重启加载 WorkspaceStore 失败: %v", err)
	}
	if len(ws2.Index().Buffers) != 2 {
		t.Fatalf("重启后缓冲区数量 = %d, 期望 2", len(ws2.Index().Buffers))
	}
}

func TestWorkspaceOpenTabsPersistenceAndClosePreservesBuffer(t *testing.T) {
	dir := t.TempDir()
	ws, err := NewWorkspaceStore(dir, "初始内容", true)
	if err != nil {
		t.Fatalf("NewWorkspaceStore 失败: %v", err)
	}
	b1, _ := ws.ActiveBuffer()
	b2, err := ws.CreateBuffer("笔记二", "", "第二篇正文")
	if err != nil {
		t.Fatalf("CreateBuffer 失败: %v", err)
	}
	if len(ws.Index().OpenTabs) != 2 {
		t.Fatalf("新建后 OpenTabs 数量应为 2，实际 %v", ws.Index().OpenTabs)
	}

	// 关闭 b2 标签，仅从标签栏移除，绝不删除缓冲区或磁盘内容
	nextID, err := ws.CloseTab(b2.ID)
	if err != nil {
		t.Fatalf("CloseTab 失败: %v", err)
	}
	if nextID != b1.ID || len(ws.Index().OpenTabs) != 1 {
		t.Fatalf("CloseTab 结果异常: next=%s tabs=%v", nextID, ws.Index().OpenTabs)
	}
	if ws.BufferByID(b2.ID) == nil {
		t.Fatal("关闭标签不应删除缓冲区元数据")
	}
	content, err := ws.LoadBufferContent(b2.ID)
	if err != nil || content != "第二篇正文" {
		t.Fatalf("关闭标签不应删除磁盘正文: content=%q err=%v", content, err)
	}

	// 仅剩 1 个标签时拒绝继续关闭
	if _, err := ws.CloseTab(b1.ID); err == nil {
		t.Fatal("仅剩 1 个标签时 CloseTab 应返回错误")
	}

	// 重新加载后 OpenTabs 仍保持关闭状态，且 b2 完好
	ws2, err := NewWorkspaceStore(dir, "unused", false)
	if err != nil {
		t.Fatalf("重启加载失败: %v", err)
	}
	if len(ws2.Index().OpenTabs) != 1 || ws2.Index().OpenTabs[0] != b1.ID {
		t.Fatalf("重启后 OpenTabs 未持久化: %v", ws2.Index().OpenTabs)
	}
	if ws2.BufferByID(b2.ID) == nil {
		t.Fatal("重启后已关闭标签的缓冲区应仍存在")
	}

	// 重新打开标签
	if err := ws2.OpenTab(b2.ID); err != nil {
		t.Fatalf("OpenTab 失败: %v", err)
	}
	if len(ws2.Index().OpenTabs) != 2 {
		t.Fatalf("OpenTab 后数量应为 2: %v", ws2.Index().OpenTabs)
	}

	// 偏好设置持久化验证
	ac := false
	ad := false
	ws2.Index().DefaultLanguage = "python"
	ws2.Index().FontSize = 16
	ws2.Index().AutoCloseBrackets = &ac
	ws2.Index().AutoDetectOnPaste = &ad
	if err := ws2.SaveIndex(); err != nil {
		t.Fatalf("SaveIndex 失败: %v", err)
	}
	ws3, err := NewWorkspaceStore(dir, "unused", false)
	if err != nil {
		t.Fatalf("第三次加载失败: %v", err)
	}
	idx := ws3.Index()
	if idx.DefaultLanguage != "python" || idx.FontSize != 16 || *idx.AutoCloseBrackets || *idx.AutoDetectOnPaste {
		t.Fatalf("偏好设置重启未恢复: %+v", idx)
	}
}
