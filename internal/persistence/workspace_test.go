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
