package persistence

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreSaveLoadAndRestoreState(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore 失败: %v", err)
	}

	content := "∞∞∞go\npackage main\nfunc main() {}\n"
	state := ViewState{
		CursorByteOffset: 18,
		ScrollY:          120.5,
		FoldedBlockIDs:   []string{"blk-0001"},
		FoldedLines:      []int{0, 12},
		BlockCursors:     map[string]int{"blk-0001": 10},
		DarkTheme:        false,
		Wrap:             false,
		ShowSidebar:      true,
		CleanExit:        true,
	}
	if err := store.Save(content, state); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if !loaded.Exists || loaded.Recovered {
		t.Fatalf("加载标记异常: %+v", loaded)
	}
	if loaded.Content != content {
		t.Fatalf("正文不一致: %q", loaded.Content)
	}
	if loaded.State.CursorByteOffset != 18 || len(loaded.State.FoldedBlockIDs) != 1 || loaded.State.DarkTheme {
		t.Fatalf("状态恢复不一致: %+v", loaded.State)
	}
	if _, err := os.Stat(filepath.Join(dir, documentFileName)); err != nil {
		t.Fatalf("主文档文件不存在: %v", err)
	}
}

func TestCrashRecoveryAndAutosave(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore 失败: %v", err)
	}
	if err := store.Save("旧版本内容", ViewState{CleanExit: true}); err != nil {
		t.Fatalf("保存初始版本失败: %v", err)
	}
	if err := store.WriteRecovery("崩溃前未保存的新内容 🚀", ViewState{CursorByteOffset: 6}); err != nil {
		t.Fatalf("写入恢复快照失败: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load 恢复失败: %v", err)
	}
	if !loaded.Recovered {
		t.Fatal("期望 Recovered=true")
	}
	if loaded.Content != "崩溃前未保存的新内容 🚀" {
		t.Fatalf("恢复内容错误: %q", loaded.Content)
	}

	savedCh := make(chan struct{}, 1)
	saver := NewAutosaver(store, 40*time.Millisecond, func(_ time.Time, err error) {
		if err == nil {
			select {
			case savedCh <- struct{}{}:
			default:
			}
		}
	})
	saver.Schedule("防抖自动保存内容", ViewState{DarkTheme: true})
	select {
	case <-savedCh:
	case <-time.After(time.Second):
		t.Fatal("防抖自动保存超时未触发")
	}
	if err := saver.Close("退出前内容", ViewState{DarkTheme: true}); err != nil {
		t.Fatalf("Close 保存失败: %v", err)
	}
	final, _ := store.Load()
	if final.Content != "退出前内容" || !final.State.CleanExit || final.Recovered {
		t.Fatalf("干净退出后加载结果异常: %+v", final)
	}
}
