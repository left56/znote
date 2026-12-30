package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/i18n"
	"github.com/left56/znote/internal/langservice"
	"github.com/left56/znote/internal/persistence"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// SettingsTab 描述偏好设置弹窗左侧导航页签。
type SettingsTab uint8

const (
	SettingsTabGeneral SettingsTab = iota
	SettingsTabAppearance
	SettingsTabEditing
	SettingsTabKeyBindings
)

// SettingsTab 返回当前偏好设置弹窗选中的页签（供测试驱动）。
func (a *App) SettingsTab() SettingsTab { return a.settingsTab }

// SetSettingsTab 切换偏好设置弹窗页签。
func (a *App) SetSettingsTab(tab SettingsTab) {
	a.settingsTab = tab
	if tab != SettingsTabKeyBindings {
		a.recordingBindingAction = ""
	}
}

var (
	settingsFontSizes     = []int{10, 11, 12, 13, 14, 15, 16, 18, 20, 22, 24, 28, 32}
	settingsBlinkChoices  = []int{0, 500, 1000, 1500}
	settingsCaretWidths   = []int{1, 2, 3}
	settingsTabWidths     = []int{2, 4, 8}
	settingsAutosaveMs    = []int{300, 800, 1500, 3000}
	settingsGlobalHotkeys = []string{
		"H", "Space", "N", "E", "J", "K", "O", "G", "S",
		"A", "B", "C", "D", "F", "I", "L", "M", "P", "Q", "R", "T", "U", "V", "W", "X", "Y", "Z",
		"0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
		"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12",
	}
)

func (a *App) fontFamilyChoices() []string {
	embedded := EmbeddedDefaultFontFamily()
	fonts := a.AvailableMonoFonts()
	seen := map[string]bool{
		embedded:                      true,
		persistence.SystemFontFamily:  true,
		persistence.ClassicFontFamily: true,
	}
	out := make([]string, 0, len(fonts)+3)
	out = append(out, embedded, persistence.SystemFontFamily, persistence.ClassicFontFamily)
	for _, f := range fonts {
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	if cur := strings.TrimSpace(a.fontFamily); cur != "" && !seen[cur] {
		out = append(out, cur)
	}
	return out
}

func (a *App) fontFamilyLabel(f string) string {
	switch f {
	case "", EmbeddedDefaultFontFamily():
		return a.Tf("settings.font_embedded_sfx", EmbeddedDefaultFontFamily())
	case persistence.SystemFontFamily:
		return a.T("settings.font_system")
	case persistence.ClassicFontFamily:
		return a.T("settings.font_classic")
	default:
		return f
	}
}

func (a *App) blinkChoiceLabel(ms int) string {
	switch ms {
	case 0:
		return a.T("settings.blink_off")
	case 1000:
		return a.T("settings.blink_default")
	default:
		return fmt.Sprintf("%d ms", ms)
	}
}

func (a *App) renderSettingsModal() {
	closed := ui.Modal(&a.modalOpen, a.T("settings.title"), ui.ModalSpec{Width: 740}, func() {
		a.fontSizeChoice = int(a.FontSize())
		a.caretWidthChoice = int(a.CaretWidth())

		ui.Row().FillWidth().Height(520).Border(1, a.theme.Border).Radius(8).Background(a.theme.Background).Children(func() {
			// 左侧导航栏（对标 Heynote Settings）
			ui.Column().Width(148).FillHeight().Background(a.theme.Card).Pad(8).Gap(4).Children(func() {
				tabs := []struct {
					tab   SettingsTab
					label string
				}{
					{SettingsTabGeneral, a.T("settings.tab_general")},
					{SettingsTabAppearance, a.T("settings.tab_appearance")},
					{SettingsTabEditing, a.T("settings.tab_editing")},
					{SettingsTabKeyBindings, a.T("settings.tab_keybindings")},
				}
				for _, item := range tabs {
					t := item
					active := a.settingsTab == t.tab
					row := ui.Row().FillWidth().Height(34).PadX(12).Radius(6).Items(ui.Center)
					fg := a.theme.Foreground
					weight := gfx.WeightRegular
					if active {
						row = row.Background(a.theme.Accent)
						fg = a.theme.AccentForeground
						weight = gfx.WeightMedium
					} else {
						row = row.Hover(ui.Look{}.Background(modalRowHoverColor(a.darkTheme)))
					}
					row = row.Hit(ui.ID(), "settings-tab-"+t.label)
					if row.Clicked() {
						a.SetSettingsTab(t.tab)
					}
					row.Children(func() {
						ui.Text(t.label).FontSize(13).Weight(weight).Color(fg)
					})
				}
				ui.Spacer()
				ui.Column().PadX(8).PadBottom(4).Gap(2).Children(func() {
					ui.Text("znote").FontSize(11).Weight(gfx.WeightSemibold).Muted()
					ui.Text(a.T("settings.brand_sub")).FontSize(10).Muted()
				})
			})

			ui.Row().Width(1).FillHeight().Background(a.theme.Border)

			// 右侧滚动内容区
			ui.Scroll().Fill().AlwaysScrollbars().ScrollbarSize(8).
				Bars(components.ScrollBarStyle{Inset: 3, MinThumb: 32}).
				Children(func() {
					ui.Column().FillWidth().PadTop(12).PadBottom(16).PadLeft(18).PadRight(22).Gap(10).Children(func() {
						switch a.settingsTab {
						case SettingsTabGeneral:
							a.renderSettingsGeneralTab()
						case SettingsTabAppearance:
							a.renderSettingsAppearanceTab()
						case SettingsTabEditing:
							a.renderSettingsEditingTab()
						case SettingsTabKeyBindings:
							a.renderSettingsKeyBindingsTab()
						}
					})
				})
		})
	}, func() {
		ui.Row().Grow(1).FillWidth().Items(ui.Center).Children(func() {
			ui.Text(a.T("settings.autosave_hint")).FontSize(11).Muted()
			ui.Spacer()
			if ui.Button(a.T("common.done")).Small().Clicked() {
				a.CloseModal()
			}
		})
	})
	if closed || !a.modalOpen {
		a.CloseModal()
	}
}

func (a *App) settingsSectionTitle(text string) {
	ui.Text(text).FontSize(13).Weight(gfx.WeightSemibold).Color(a.theme.Foreground)
}

func (a *App) renderSettingsGeneralTab() {
	// 0. 界面语言切换（即时生效）
	ui.Row().FillWidth().Items(ui.Center).Gap(12).Children(func() {
		a.settingsSectionTitle(a.T("settings.language"))
		ui.Spacer()
		if ui.Select(&a.uiLang, i18n.SupportedLocales(), i18n.LocaleDisplayName).Width(160).Changed() {
			a.SetUILanguage(a.uiLang)
		}
	})

	ui.Divider()

	// 1. 全局快捷键呼出
	ui.Column().FillWidth().Gap(6).Children(func() {
		a.settingsSectionTitle(a.T("settings.hotkey_section"))
		hkEnable := ui.Checkbox(&a.appConfig.GlobalHotkey.Enabled, a.T("settings.hotkey_enable"))
		if hkEnable.Changed() {
			_ = a.SetGlobalHotkey(a.appConfig.GlobalHotkey)
		}

		row := ui.Row().FillWidth().PadX(10).PadY(6).Gap(10).Radius(6).
			Background(a.theme.Card).Border(1, a.theme.Border).Items(ui.Center)
		row.Children(func() {
			metaCB := ui.Checkbox(&a.appConfig.GlobalHotkey.Meta, "⌘").Disabled(!a.appConfig.GlobalHotkey.Enabled)
			shiftCB := ui.Checkbox(&a.appConfig.GlobalHotkey.Shift, "⇧").Disabled(!a.appConfig.GlobalHotkey.Enabled)
			ctrlCB := ui.Checkbox(&a.appConfig.GlobalHotkey.Ctrl, "⌃").Disabled(!a.appConfig.GlobalHotkey.Enabled)
			altCB := ui.Checkbox(&a.appConfig.GlobalHotkey.Alt, "⌥").Disabled(!a.appConfig.GlobalHotkey.Enabled)
			keySel := ui.Select(&a.appConfig.GlobalHotkey.Key, settingsGlobalHotkeys, func(k string) string {
				if k == "Space" || k == "SPACE" {
					return "Space"
				}
				return k
			}).Width(92).Disabled(!a.appConfig.GlobalHotkey.Enabled)
			if metaCB.Changed() || shiftCB.Changed() || ctrlCB.Changed() || altCB.Changed() || keySel.Changed() {
				if !a.appConfig.GlobalHotkey.Meta && !a.appConfig.GlobalHotkey.Shift && !a.appConfig.GlobalHotkey.Ctrl && !a.appConfig.GlobalHotkey.Alt {
					a.appConfig.GlobalHotkey.Meta = true
				}
				_ = a.SetGlobalHotkey(a.appConfig.GlobalHotkey)
			}
		})
		if a.hotkeyErr != "" {
			ui.Text(a.Tf("settings.hotkey_reg_err", a.hotkeyErr)).FontSize(11).Color(a.theme.Danger)
		} else if a.appConfig.GlobalHotkey.Enabled {
			combo := globalHotkeyDisplay(
				a.appConfig.GlobalHotkey.Key,
				a.appConfig.GlobalHotkey.Meta,
				a.appConfig.GlobalHotkey.Shift,
				a.appConfig.GlobalHotkey.Ctrl,
				a.appConfig.GlobalHotkey.Alt,
			)
			ui.Text(a.Tf("settings.hotkey_current", combo)).FontSize(11).Muted()
		} else {
			ui.Text(a.T("settings.hotkey_disabled")).FontSize(11).Muted()
		}
	})

	ui.Divider()

	// 2. 窗口与应用
	ui.Column().FillWidth().Gap(5).Children(func() {
		a.settingsSectionTitle(a.T("settings.window_section"))
		if ui.Checkbox(&a.appConfig.AlwaysOnTop, a.T("settings.always_on_top")).Changed() {
			_ = a.SetAlwaysOnTop(a.appConfig.AlwaysOnTop)
		}
		if ui.Checkbox(&a.appConfig.ShowInMenuBar, a.T("settings.show_in_menubar")).Changed() {
			_ = a.SetShowInMenuBar(a.appConfig.ShowInMenuBar)
		}
		if ui.Checkbox(&a.appConfig.StartHidden, a.T("settings.start_hidden")).Changed() {
			a.SetStartHidden(a.appConfig.StartHidden)
		}
		if a.appConfig.StartHidden && !a.appConfig.GlobalHotkey.Enabled && !a.appConfig.ShowInMenuBar {
			ui.Text(a.T("settings.start_hidden_hint")).FontSize(11).Muted()
		}
	})

	ui.Divider()

	// 3. 笔记存储路径与 macOS iCloud 同步（互斥，仅可开启其一）
	ui.Column().FillWidth().Gap(8).Children(func() {
		ui.Column().FillWidth().Gap(2).Children(func() {
			a.settingsSectionTitle(a.T("settings.path_section"))
			ui.Text(a.T("settings.path_mutex_hint")).FontSize(11).Muted()
		})

		// 选项 1：macOS iCloud 同步
		if a.ICloudSupported() {
			ui.Column().FillWidth().Gap(3).Children(func() {
				if ui.Checkbox(&a.appConfig.ICloudSync, a.T("settings.icloud_enable")).Changed() {
					_ = a.SetICloudSync(a.appConfig.ICloudSync)
				}
				ui.Column().FillWidth().PadLeft(24).Gap(2).Children(func() {
					if a.ICloudAvailable() {
						ui.Text(a.T("settings.icloud_ready")).FontSize(10).Color(a.theme.Primary)
					} else {
						ui.Text(a.T("settings.icloud_missing")).FontSize(10).Muted()
					}
					ui.Wrap(a.ICloudDir()).FontSize(10).Mono().Muted()
				})
			})
		}

		// 选项 2：自定义存储路径
		ui.Column().FillWidth().Gap(5).Children(func() {
			if ui.Checkbox(&a.appConfig.UseCustomPath, a.T("settings.custom_path_enable")).Changed() {
				if a.appConfig.UseCustomPath {
					if strings.TrimSpace(a.customPathInput) != "" {
						_ = a.SetCustomBufferPath(true, a.customPathInput)
					} else {
						if a.appConfig.ICloudSync {
							_ = a.SetICloudSync(false)
						}
						a.appConfig.UseCustomPath = true
						a.saveAppConfig()
						a.pathErr = a.T("settings.custom_path_pick_err")
					}
				} else {
					_ = a.SetCustomBufferPath(false, a.customPathInput)
				}
			}
			ui.Row().FillWidth().PadLeft(24).Gap(6).Items(ui.Center).Children(func() {
				ui.TextField(&a.customPathInput, a.T("settings.custom_path_label"), a.T("settings.custom_path_ph")).
					FillWidth().Disabled(!a.appConfig.UseCustomPath)
				if ui.Button(a.T("common.browse")).Small().Outline().Disabled(!a.appConfig.UseCustomPath).Clicked() {
					if chosen, err := a.pickDirectory(a.ActiveBufferDir()); err == nil && strings.TrimSpace(chosen) != "" {
						a.customPathInput = chosen
						_ = a.SetCustomBufferPath(true, chosen)
					} else if err != nil && !strings.Contains(strings.ToLower(err.Error()), "cancel") {
						a.pathErr = err.Error()
					}
				}
				if ui.Button(a.T("common.apply")).Small().Disabled(!a.appConfig.UseCustomPath).Clicked() {
					_ = a.SetCustomBufferPath(true, a.customPathInput)
				}
			})
		})

		// 当前生效路径状态栏
		activeDir := a.ActiveBufferDir()
		if activeDir == "" {
			activeDir = a.T("settings.memory_mode")
		}
		ui.Row().FillWidth().PadX(10).PadY(6).Gap(8).Radius(6).
			Background(a.theme.Card).Border(1, a.theme.Border).Items(ui.Center).Children(func() {
			ui.Column().Fill().Gap(1).Children(func() {
				ui.Text(a.T("settings.active_dir_label")).FontSize(10).Muted()
				ui.Wrap(activeDir).FontSize(11).Mono().Color(a.theme.Foreground)
			})
			if a.ActiveBufferDir() != "" {
				if ui.Button(a.T("settings.open_in_finder")).XSmall().Outline().Clicked() {
					if err := a.openDirectoryInFileManager(a.ActiveBufferDir()); err != nil {
						a.pathErr = err.Error()
					}
				}
			}
		})
		if a.pathErr != "" {
			ui.Text(a.pathErr).FontSize(11).Color(a.theme.Danger)
		}
	})
}

func (a *App) renderSettingsAppearanceTab() {
	// 主题切换
	ui.Column().FillWidth().Gap(6).Children(func() {
		a.settingsSectionTitle(a.T("settings.theme_section"))
		ui.Row().Gap(8).Items(ui.Center).Children(func() {
			themeChip := func(label string, active bool, onClick func()) {
				bg, border, fg := a.theme.Card, a.theme.Border, a.theme.Foreground
				weight := gfx.WeightRegular
				if active {
					bg, border, fg = a.theme.Accent, a.theme.Accent, a.theme.AccentForeground
					weight = gfx.WeightMedium
				}
				chip := ui.Row().Height(28).PadX(14).Radius(6).Items(ui.Center).Justify(ui.Center).
					Background(bg).Border(1, border)
				if !active {
					chip = chip.Hover(ui.Look{}.Background(modalRowHoverColor(a.darkTheme)))
				}
				chip = chip.Hit(ui.ID(), "theme-"+label)
				if chip.Clicked() {
					onClick()
				}
				chip.Children(func() {
					ui.Text(label).FontSize(12).Weight(weight).Color(fg)
				})
			}
			themeChip(a.T("settings.theme_system"), a.ThemeMode() == persistence.ThemeModeSystem, func() {
				a.SetThemeMode(persistence.ThemeModeSystem)
			})
			themeChip(a.T("settings.theme_dark"), a.ThemeMode() == persistence.ThemeModeDark, func() {
				a.SetThemeMode(persistence.ThemeModeDark)
			})
			themeChip(a.T("settings.theme_light"), a.ThemeMode() == persistence.ThemeModeLight, func() {
				a.SetThemeMode(persistence.ThemeModeLight)
			})
		})
	})

	ui.Divider()

	// 编辑器显示开关
	ui.Column().FillWidth().Gap(4).Children(func() {
		a.settingsSectionTitle(a.T("settings.display_section"))
		if ui.Checkbox(&a.showLineNumbers, a.T("settings.show_line_numbers")).Changed() {
			a.SetShowLineNumbers(a.showLineNumbers)
		}
		if ui.Checkbox(&a.showWhitespace, a.T("settings.show_whitespace")).Changed() {
			a.SetShowWhitespace(a.showWhitespace)
		}
		if ui.Checkbox(&a.showIndentGuides, a.T("settings.show_indent_guides")).Changed() {
			a.SetShowIndentGuides(a.showIndentGuides)
		}
		if ui.Checkbox(&a.showEOL, a.T("settings.show_eol")).Changed() {
			a.SetShowEOL(a.showEOL)
		}
		if ui.Checkbox(&a.showColorPreviews, a.T("settings.show_colors")).Changed() {
			a.SetShowColorPreviews(a.showColorPreviews)
		}
		if ui.Checkbox(&a.highlightCurrentLine, a.T("settings.highlight_line")).Changed() {
			a.SetHighlightCurrentLine(a.highlightCurrentLine)
		}
		if ui.Checkbox(&a.matchBrackets, a.T("settings.match_brackets")).Changed() {
			a.SetMatchBrackets(a.matchBrackets)
		}
	})

	ui.Divider()

	// 字体与字号并列
	ui.Row().FillWidth().Gap(14).Children(func() {
		ui.Column().Grow(2).Gap(6).Children(func() {
			a.settingsSectionTitle(a.T("settings.font_family"))
			if ui.Select(&a.fontFamily, a.fontFamilyChoices(), a.fontFamilyLabel).FillWidth().Changed() {
				a.SetFontFamily(a.fontFamily)
			}
		})
		ui.Column().Grow(1).Gap(6).Children(func() {
			a.settingsSectionTitle(a.T("settings.font_size"))
			if ui.Select(&a.fontSizeChoice, settingsFontSizes, func(sz int) string {
				return fmt.Sprintf("%dpx", sz)
			}).FillWidth().Changed() {
				a.SetFontSize(float32(a.fontSizeChoice))
			}
		})
	})

	// 光标闪烁与宽度并列
	ui.Row().FillWidth().Gap(14).Children(func() {
		ui.Column().Grow(2).Gap(6).Children(func() {
			a.settingsSectionTitle(a.T("settings.cursor_blink"))
			if ui.Select(&a.cursorBlinkMs, settingsBlinkChoices, a.blinkChoiceLabel).FillWidth().Changed() {
				a.SetCursorBlinkMs(a.cursorBlinkMs)
			}
		})
		ui.Column().Grow(1).Gap(6).Children(func() {
			a.settingsSectionTitle(a.T("settings.caret_width"))
			if ui.Select(&a.caretWidthChoice, settingsCaretWidths, func(w int) string {
				return fmt.Sprintf("%dpx", w)
			}).FillWidth().Changed() {
				a.SetCaretWidth(float32(a.caretWidthChoice))
			}
		})
	})

	ui.Divider()

	// 标签栏与侧边栏
	ui.Column().FillWidth().Gap(4).Children(func() {
		a.settingsSectionTitle(a.T("settings.tabs_sidebar"))
		if ui.Checkbox(&a.showTabs, a.T("settings.show_tabs")).Changed() {
			a.SetShowTabs(a.showTabs)
		}
		if ui.Checkbox(&a.showSidebar, a.T("settings.show_sidebar")).Changed() {
			a.SetShowSidebar(a.showSidebar)
		}
	})
}

func (a *App) renderSettingsEditingTab() {
	ui.Column().FillWidth().Gap(6).Children(func() {
		a.settingsSectionTitle(a.T("settings.default_lang"))
		if ui.Select(&a.defaultLanguage, blockengine.SupportedLanguages, langservice.DisplayName).Width(240).Changed() {
			a.SetDefaultLanguage(a.defaultLanguage)
		}
	})

	ui.Row().FillWidth().Gap(14).Children(func() {
		ui.Column().Fill().Gap(6).Children(func() {
			a.settingsSectionTitle(a.T("settings.tab_width"))
			if ui.Select(&a.tabWidth, settingsTabWidths, func(w int) string {
				return a.Tf("settings.tab_spaces_fmt", w)
			}).FillWidth().Changed() {
				a.SetTabWidth(a.tabWidth)
			}
		})
		ui.Column().Fill().Gap(6).Children(func() {
			a.settingsSectionTitle(a.T("settings.autosave_delay"))
			if ui.Select(&a.autosaveDelayMs, settingsAutosaveMs, func(ms int) string {
				return fmt.Sprintf("%d ms", ms)
			}).FillWidth().Changed() {
				a.SetAutosaveDelayMs(a.autosaveDelayMs)
			}
		})
	})

	ui.Divider()

	ui.Column().FillWidth().Gap(6).Children(func() {
		a.settingsSectionTitle(a.T("settings.editing_section"))
		if ui.Checkbox(&a.wrap, a.T("settings.wrap")).Changed() {
			a.SetWrap(a.wrap)
		}
		if ui.Checkbox(&a.autoCloseBrackets, a.T("settings.auto_close")).Changed() {
			a.SetAutoCloseBrackets(a.autoCloseBrackets)
		}
		if ui.Checkbox(&a.autoIndent, a.T("settings.auto_indent")).Changed() {
			a.SetAutoIndent(a.autoIndent)
		}
		if ui.Checkbox(&a.useSpaces, a.T("settings.use_spaces")).Changed() {
			a.SetUseSpaces(a.useSpaces)
		}
		if ui.Checkbox(&a.autoDetectOnPaste, a.T("settings.auto_detect_paste")).Changed() {
			a.SetAutoDetectOnPaste(a.autoDetectOnPaste)
		}
	})
}

func (a *App) renderSettingsKeyBindingsTab() {
	ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
		ui.TextField(&a.keyBindingQuery, a.T("settings.kb_search_label"), a.T("settings.kb_search_ph")).FillWidth()
		if ui.Button(a.T("settings.kb_reset_all")).Small().Outline().Clicked() {
			a.recordingBindingAction = ""
			a.ResetAllKeyBindings()
		}
	})

	if a.recordingBindingAction != "" {
		spec, _ := keyBindingSpecByID(a.recordingBindingAction)
		ui.Text(a.Tf("settings.kb_recording_hint", a.T(spec.Title))).
			FontSize(11).Color(a.theme.Primary)
	} else {
		ui.Text(a.T("settings.kb_default_hint")).FontSize(11).Muted()
	}

	q := strings.ToLower(strings.TrimSpace(a.keyBindingQuery))
	activeBg, activeBorder, activeFg := activeSidebarRowColors(a.darkTheme)

	ui.Column().FillWidth().Gap(4).Children(func() {
		for i, spec := range DefaultKeyBindingSpecs() {
			sp := spec
			title := a.T(sp.Title)
			cat := a.T(sp.Category)
			display := a.KeyBindingDisplay(sp.ID)
			if q != "" {
				hay := strings.ToLower(title + " " + cat + " " + display + " " + a.KeyBinding(sp.ID))
				if !strings.Contains(hay, q) {
					continue
				}
			}
			ui.KeyInt(i)
			recording := a.recordingBindingAction == sp.ID
			modified := a.KeyBinding(sp.ID) != sp.DefaultCombo

			row := ui.Row().FillWidth().Height(36).PadX(10).Gap(8).Radius(6).Items(ui.Center).
				Background(a.theme.Card).Border(1, a.theme.Border)
			if recording {
				row = row.Background(activeBg).Border(1, activeBorder)
			}
			row.Children(func() {
				ui.Column().Fill().Gap(0).Children(func() {
					ui.Text(title).FontSize(12).Color(a.theme.Foreground)
					ui.Text(cat).FontSize(10).Muted()
				})
				if modified && !recording {
					if ui.Button(a.T("common.reset")).XSmall().Ghost().Clicked() {
						a.ResetKeyBinding(sp.ID)
					}
				}
				btnLabel := display
				if recording {
					btnLabel = a.T("settings.kb_press_key")
				} else if btnLabel == "" {
					btnLabel = a.T("settings.kb_unbound")
				}
				pill := ui.Row().Height(24).PadX(10).Radius(5).Items(ui.Center).Justify(ui.Center).
					Background(a.theme.Background).Border(1, a.theme.Border)
				fg := a.theme.Foreground
				if recording {
					pill = pill.Background(activeBg).Border(1, activeBorder)
					fg = activeFg
				} else if display == "" {
					fg = a.theme.MutedForeground
				}
				pill = pill.Hit(ui.ID(), "kb-"+sp.ID)
				if pill.Clicked() {
					if recording {
						a.recordingBindingAction = ""
					} else {
						a.recordingBindingAction = sp.ID
					}
				}
				pill.Children(func() {
					ui.Text(btnLabel).FontSize(11).Mono().Color(fg)
				})
			})
		}
	})
}
