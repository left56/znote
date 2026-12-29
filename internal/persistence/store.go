// Package persistence 提供独立于 Viva 的文档持久化、防抖自动保存与异常退出恢复能力。
// 磁盘采用人类可直接检视的纯 UTF-8 文本文件与 JSON 状态元数据文件。
package persistence

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	documentFileName = "scratchpad.heynote.txt"
	stateFileName    = "scratchpad.state.json"
	recoveryFileName = "scratchpad.recovery.txt"
)

// ViewState 保存除正文外的编辑器状态元数据（光标、滚动位置、折叠块、主题等）。
type ViewState struct {
	CursorByteOffset int            `json:"cursor_byte_offset"`
	ScrollY          float32        `json:"scroll_y"`
	FoldedBlockIDs   []string       `json:"folded_block_ids,omitempty"`
	FoldedLines      []int          `json:"folded_lines,omitempty"`
	BlockCursors     map[string]int `json:"block_cursors,omitempty"`
	DarkTheme        bool           `json:"dark_theme"`
	Wrap             bool           `json:"wrap"`
	ShowSidebar      bool           `json:"show_sidebar"`
	SavedAt          time.Time      `json:"saved_at"`
	CleanExit        bool           `json:"clean_exit"`
}

// DefaultViewState 返回合理的初始视图状态。
func DefaultViewState() ViewState {
	return ViewState{
		DarkTheme:   true,
		Wrap:        true,
		ShowSidebar: true,
		CleanExit:   true,
	}
}

// LoadedDocument 是从磁盘加载后的结果快照。
type LoadedDocument struct {
	Content   string
	State     ViewState
	Recovered bool
	Exists    bool
}

// Store 负责本地草稿本目录的原子读写与崩溃恢复。
type Store struct {
	dir string
}

// NewStore 创建指向指定数据目录的持久化存储实例。
func NewStore(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("数据目录路径不能为空")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir 返回数据存储目录路径。
func (s *Store) Dir() string { return s.dir }

func (s *Store) docPath() string      { return filepath.Join(s.dir, documentFileName) }
func (s *Store) statePath() string    { return filepath.Join(s.dir, stateFileName) }
func (s *Store) recoveryPath() string { return filepath.Join(s.dir, recoveryFileName) }

// Load 从磁盘读取主文档与视图状态。若上次未正常退出且存在不同的恢复文件，则优先恢复。
func (s *Store) Load() (LoadedDocument, error) {
	result := LoadedDocument{
		State: DefaultViewState(),
	}

	stateData, stateErr := os.ReadFile(s.statePath())
	if stateErr == nil {
		if err := json.Unmarshal(stateData, &result.State); err != nil {
			// 元数据损坏时退回默认值，但尽量保留主文档正文。
			result.State = DefaultViewState()
		}
	} else if !errors.Is(stateErr, os.ErrNotExist) {
		return result, fmt.Errorf("读取状态文件失败: %w", stateErr)
	}

	mainData, mainErr := os.ReadFile(s.docPath())
	hasMain := mainErr == nil
	if mainErr != nil && !errors.Is(mainErr, os.ErrNotExist) {
		return result, fmt.Errorf("读取主文档失败: %w", mainErr)
	}
	if hasMain {
		result.Content = string(mainData)
		result.Exists = true
	}

	recData, recErr := os.ReadFile(s.recoveryPath())
	if recErr == nil && !result.State.CleanExit {
		recContent := string(recData)
		if !hasMain || recContent != result.Content {
			result.Content = recContent
			result.Recovered = true
			result.Exists = true
		}
	}

	return result, nil
}

// Save 原子保存主文档正文与视图状态，并可选择清理恢复文件。
func (s *Store) Save(content string, state ViewState) error {
	state.SavedAt = time.Now()
	if err := atomicWriteFile(s.docPath(), []byte(content), 0o644); err != nil {
		return fmt.Errorf("保存主文档失败: %w", err)
	}
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化状态失败: %w", err)
	}
	if err := atomicWriteFile(s.statePath(), encoded, 0o644); err != nil {
		return fmt.Errorf("保存状态文件失败: %w", err)
	}
	if state.CleanExit {
		_ = os.Remove(s.recoveryPath())
	}
	return nil
}

// WriteRecovery 写入崩溃恢复快照（在运行期间发生未提交修改时调用）。
func (s *Store) WriteRecovery(content string, state ViewState) error {
	state.CleanExit = false
	state.SavedAt = time.Now()
	if err := atomicWriteFile(s.recoveryPath(), []byte(content), 0o644); err != nil {
		return fmt.Errorf("写入恢复快照失败: %w", err)
	}
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化恢复状态失败: %w", err)
	}
	return atomicWriteFile(s.statePath(), encoded, 0o644)
}

// MarkDirtyOnDisk 在进程启动后将状态标记为未干净退出，便于检测崩溃。
func (s *Store) MarkSessionActive(state ViewState) error {
	state.CleanExit = false
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(s.statePath(), encoded, 0o644)
}

// atomicWriteFile 通过临时文件 + fsync + rename 实现原子落盘。
func atomicWriteFile(target string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".znote-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	success := false
	defer func() {
		if !success {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	success = true
	return nil
}
