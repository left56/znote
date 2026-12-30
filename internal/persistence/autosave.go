package persistence

import (
	"sync"
	"time"
)

// Autosaver 提供防抖自动保存调度，避免每次按键都触发同步磁盘 I/O。
type Autosaver struct {
	store    *Store
	debounce time.Duration

	mu      sync.Mutex
	timer   *time.Timer
	dirty   bool
	content string
	state   ViewState
	onSaved func(time.Time, error)
}

// NewAutosaver 创建防抖自动保存器。若 debounce <= 0，默认使用 800ms。
func NewAutosaver(store *Store, debounce time.Duration, onSaved func(time.Time, error)) *Autosaver {
	if debounce <= 0 {
		debounce = 800 * time.Millisecond
	}
	return &Autosaver{
		store:    store,
		debounce: debounce,
		onSaved:  onSaved,
	}
}

// SetDebounce 动态更新自动保存防抖间隔（毫秒/时长）。
func (a *Autosaver) SetDebounce(debounce time.Duration) {
	if a == nil {
		return
	}
	if debounce <= 0 {
		debounce = 800 * time.Millisecond
	}
	a.mu.Lock()
	a.debounce = debounce
	a.mu.Unlock()
}

// Schedule 标记内容已修改并在防抖窗口结束后异步写入磁盘与恢复快照。
func (a *Autosaver) Schedule(content string, state ViewState) {
	if a == nil || a.store == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.dirty = true
	a.content = content
	a.state = state
	if a.timer != nil {
		a.timer.Stop()
	}
	a.timer = time.AfterFunc(a.debounce, func() {
		_ = a.flush(false)
	})
}

// FlushNow 立即执行一次保存。cleanExit=true 时同时清理恢复文件。
func (a *Autosaver) FlushNow(content string, state ViewState, cleanExit bool) error {
	if a == nil || a.store == nil {
		return nil
	}
	a.mu.Lock()
	if a.timer != nil {
		a.timer.Stop()
		a.timer = nil
	}
	a.dirty = true
	a.content = content
	a.state = state
	a.mu.Unlock()
	return a.flush(cleanExit)
}

func (a *Autosaver) flush(cleanExit bool) error {
	a.mu.Lock()
	if !a.dirty {
		a.mu.Unlock()
		return nil
	}
	content := a.content
	state := a.state
	state.CleanExit = cleanExit
	a.dirty = false
	a.mu.Unlock()

	err := a.store.Save(content, state)
	if a.onSaved != nil {
		a.onSaved(time.Now(), err)
	}
	return err
}

// Close 停止定时器；若仍有未落盘数据则执行一次干净退出保存。
func (a *Autosaver) Close(content string, state ViewState) error {
	return a.FlushNow(content, state, true)
}
