APP_NAME := znote
BIN_DIR := bin
DIST_DIR := dist
GO ?= go
CGO_ENABLED ?= 1
GOOS ?= $(shell $(GO) env GOOS)
GOARCH ?= $(shell $(GO) env GOARCH)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
PLIST_VERSION := $(patsubst v%,%,$(VERSION))

THEME ?= system
DATA_DIR ?=
ARGS ?=
RACE ?= 0
PUBLISH ?= 0
DRAFT ?= 0
TEST_PKG ?= ./...

GO_ENV := CGO_ENABLED=$(CGO_ENABLED)
ifdef GOCACHE
GO_ENV += GOCACHE=$(GOCACHE)
endif

TEST_BUILD_FLAGS := -gcflags="all=-N -l"
ifeq ($(RACE),1)
TEST_BUILD_FLAGS += -race
endif

RELEASE_BUILD_FLAGS := -trimpath -ldflags="-s -w"

ifeq ($(GOOS),darwin)
RELEASE_ARCHIVE := $(APP_NAME)-$(VERSION)-$(GOOS)-$(GOARCH).dmg
else
RELEASE_ARCHIVE := $(APP_NAME)-$(VERSION)-$(GOOS)-$(GOARCH).tar.gz
endif
TEST_ARCHIVE := $(APP_NAME)-test-$(VERSION)-$(GOOS)-$(GOARCH).tar.gz
RELEASE_APP := $(DIST_DIR)/$(APP_NAME).app
TEST_APP := $(DIST_DIR)/$(APP_NAME)-test.app

RUN_FLAGS := --theme $(THEME)$(if $(DATA_DIR), --data-dir $(DATA_DIR),)$(if $(ARGS), $(ARGS),)
TEST_RUN_FLAGS := --data-dir $(if $(DATA_DIR),$(DATA_DIR),.znote-data) --theme $(THEME)$(if $(ARGS), $(ARGS),)

.DEFAULT_GOAL := help

.PHONY: help \
	build build-test build-screenshot build-all \
	package-test release-bin release-app release release-mac release-all release-upload-mac release-upload-all \
	run run-test run-release open-app \
	test test-short test-race cover screenshots \
	fmt vet check clean clean-data

help: ## 显示可用命令与参数说明
	@echo "znote 构建与运行脚本 (version=$(VERSION), commit=$(COMMIT), $(GOOS)/$(GOARCH))"
	@awk 'BEGIN {FS = ":.*##"; printf "\n用法: make <target> [VAR=value]\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)
	@echo ""
	@echo "常用参数覆盖:"
	@echo "  THEME=system|dark|light 启动主题（默认: $(THEME)）"
	@echo "  DATA_DIR=<path>    数据目录（默认: run 使用 ~/.znote，run-test 使用 .znote-data）"
	@echo "  RACE=1             构建测试二进制时启用竞态检测 (-race)"
	@echo "  VERSION=<ver>      指定打包版本号（默认: $(VERSION)）"
	@echo "  PUBLISH=1          release-upload-mac 上传后直接取消草稿并发布 Release"
	@echo "  DRAFT=1            release-upload-all 创建草稿 Release（默认直接发布）"
	@echo "  TEST_PKG=<pkg>     指定测试包范围（默认: $(TEST_PKG)）"
	@echo "  ARGS=\"...\"         附加传递给应用的额外命令行参数"

##@ 编译构建

build: ## 编译开发版主程序 (bin/znote)
	@mkdir -p $(BIN_DIR)
	$(GO_ENV) $(GO) build -o $(BIN_DIR)/$(APP_NAME) ./cmd/znote

build-test: ## 编译测试/调试版主程序 (bin/znote-test，支持 RACE=1)
	@mkdir -p $(BIN_DIR)
	$(GO_ENV) $(GO) build $(TEST_BUILD_FLAGS) -o $(BIN_DIR)/$(APP_NAME)-test ./cmd/znote

build-screenshot: ## 编译离屏 Metal 截图工具 (bin/screenshot-gen)
	@mkdir -p $(BIN_DIR)
	$(GO_ENV) $(GO) build -tags vivahead -o $(BIN_DIR)/screenshot-gen ./cmd/screenshot-gen

build-all: build build-test build-screenshot ## 编译全部二进制工具

##@ 测试包与 Release 打包

package-test: build-test ## 打包测试版（含 macOS .app、tar.gz 与 SHA256SUMS-test）
	@mkdir -p $(DIST_DIR)
	cp $(BIN_DIR)/$(APP_NAME)-test $(DIST_DIR)/$(APP_NAME)-test
	@if [ "$(GOOS)" = "darwin" ]; then \
		rm -rf $(TEST_APP); \
		mkdir -p $(TEST_APP)/Contents/MacOS $(TEST_APP)/Contents/Resources; \
		cp $(BIN_DIR)/$(APP_NAME)-test $(TEST_APP)/Contents/MacOS/$(APP_NAME)-test; \
		chmod +x $(TEST_APP)/Contents/MacOS/$(APP_NAME)-test; \
		cp assets/icon/AppIcon.icns $(TEST_APP)/Contents/Resources/AppIcon.icns; \
		printf '%s\n' \
			'<?xml version="1.0" encoding="UTF-8"?>' \
			'<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
			'<plist version="1.0">' \
			'<dict>' \
			'	<key>CFBundleDevelopmentRegion</key>' \
			'	<string>zh_CN</string>' \
			'	<key>CFBundleDisplayName</key>' \
			'	<string>znote (Test)</string>' \
			'	<key>CFBundleExecutable</key>' \
			'	<string>$(APP_NAME)-test</string>' \
			'	<key>CFBundleIconFile</key>' \
			'	<string>AppIcon</string>' \
			'	<key>CFBundleIdentifier</key>' \
			'	<string>com.left56.znote.test</string>' \
			'	<key>CFBundleInfoDictionaryVersion</key>' \
			'	<string>6.0</string>' \
			'	<key>CFBundleName</key>' \
			'	<string>znote (Test)</string>' \
			'	<key>CFBundlePackageType</key>' \
			'	<string>APPL</string>' \
			'	<key>CFBundleShortVersionString</key>' \
			'	<string>$(PLIST_VERSION)</string>' \
			'	<key>CFBundleVersion</key>' \
			'	<string>$(PLIST_VERSION)</string>' \
			'	<key>LSMinimumSystemVersion</key>' \
			'	<string>12.0</string>' \
			'	<key>NSHighResolutionCapable</key>' \
			'	<true/>' \
			'	<key>NSSupportsAutomaticGraphicsSwitching</key>' \
			'	<true/>' \
			'</dict>' \
			'</plist>' > $(TEST_APP)/Contents/Info.plist; \
		if command -v codesign >/dev/null 2>&1; then \
			codesign --force --sign - $(TEST_APP) 2>/dev/null || echo "警告: ad-hoc codesign 未成功，跳过签名"; \
		fi; \
		COPYFILE_DISABLE=1 tar -czf $(DIST_DIR)/$(TEST_ARCHIVE) -C $(DIST_DIR) $(APP_NAME)-test $(APP_NAME)-test.app; \
	else \
		COPYFILE_DISABLE=1 tar -czf $(DIST_DIR)/$(TEST_ARCHIVE) -C $(DIST_DIR) $(APP_NAME)-test; \
	fi
	cd $(DIST_DIR) && shasum -a 256 $(APP_NAME)-test $(TEST_ARCHIVE) > SHA256SUMS-test
	@ls -lh $(DIST_DIR)/$(APP_NAME)-test $(DIST_DIR)/$(TEST_ARCHIVE) $(DIST_DIR)/SHA256SUMS-test

release-bin: ## 编译优化并剥离符号的 Release 二进制 (dist/znote)
	@mkdir -p $(DIST_DIR)
	$(GO_ENV) $(GO) build $(RELEASE_BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME) ./cmd/znote

release-app: release-bin ## 生成 macOS Release 应用包 (dist/znote.app)
	@if [ "$(GOOS)" != "darwin" ]; then \
		echo "当前目标平台为 $(GOOS)，跳过 .app 应用包构建"; \
	else \
		rm -rf $(RELEASE_APP); \
		mkdir -p $(RELEASE_APP)/Contents/MacOS $(RELEASE_APP)/Contents/Resources; \
		cp $(DIST_DIR)/$(APP_NAME) $(RELEASE_APP)/Contents/MacOS/$(APP_NAME); \
		chmod +x $(RELEASE_APP)/Contents/MacOS/$(APP_NAME); \
		cp assets/icon/AppIcon.icns $(RELEASE_APP)/Contents/Resources/AppIcon.icns; \
		cp internal/fonts/assets/LICENSE.txt $(RELEASE_APP)/Contents/Resources/LICENSE-MapleMono.txt; \
		printf '%s\n' \
			'<?xml version="1.0" encoding="UTF-8"?>' \
			'<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
			'<plist version="1.0">' \
			'<dict>' \
			'	<key>CFBundleDevelopmentRegion</key>' \
			'	<string>zh_CN</string>' \
			'	<key>CFBundleDisplayName</key>' \
			'	<string>znote</string>' \
			'	<key>CFBundleExecutable</key>' \
			'	<string>$(APP_NAME)</string>' \
			'	<key>CFBundleIconFile</key>' \
			'	<string>AppIcon</string>' \
			'	<key>CFBundleIdentifier</key>' \
			'	<string>com.left56.znote</string>' \
			'	<key>CFBundleInfoDictionaryVersion</key>' \
			'	<string>6.0</string>' \
			'	<key>CFBundleName</key>' \
			'	<string>znote</string>' \
			'	<key>CFBundlePackageType</key>' \
			'	<string>APPL</string>' \
			'	<key>CFBundleShortVersionString</key>' \
			'	<string>$(PLIST_VERSION)</string>' \
			'	<key>CFBundleVersion</key>' \
			'	<string>$(PLIST_VERSION)</string>' \
			'	<key>LSMinimumSystemVersion</key>' \
			'	<string>12.0</string>' \
			'	<key>NSHighResolutionCapable</key>' \
			'	<true/>' \
			'	<key>NSSupportsAutomaticGraphicsSwitching</key>' \
			'	<true/>' \
			'</dict>' \
			'</plist>' > $(RELEASE_APP)/Contents/Info.plist; \
		if command -v codesign >/dev/null 2>&1; then \
			codesign --force --sign - $(RELEASE_APP) 2>/dev/null || echo "警告: ad-hoc codesign 未成功，跳过签名"; \
		fi; \
	fi

release: release-bin release-app ## 打包 Release 版（macOS 生成 .dmg，其他平台生成 .tar.gz 及 SHA256SUMS）
	@if [ "$(GOOS)" = "darwin" ]; then \
		rm -rf $(DIST_DIR)/.dmg-stage $(DIST_DIR)/$(RELEASE_ARCHIVE); \
		mkdir -p $(DIST_DIR)/.dmg-stage; \
		cp -R $(RELEASE_APP) $(DIST_DIR)/.dmg-stage/$(APP_NAME).app; \
		ln -s /Applications $(DIST_DIR)/.dmg-stage/Applications; \
		hdiutil create -volname "$(APP_NAME)" -srcfolder "$(DIST_DIR)/.dmg-stage" -ov -format UDZO "$(DIST_DIR)/$(RELEASE_ARCHIVE)"; \
		rm -rf $(DIST_DIR)/.dmg-stage; \
	else \
		COPYFILE_DISABLE=1 tar -czf $(DIST_DIR)/$(RELEASE_ARCHIVE) -C $(DIST_DIR) $(APP_NAME); \
	fi
	cd $(DIST_DIR) && shasum -a 256 $(APP_NAME) $(RELEASE_ARCHIVE) > SHA256SUMS
	cd $(DIST_DIR) && shasum -a 256 $(RELEASE_ARCHIVE) > SHA256SUMS-$(GOOS)-$(GOARCH).txt
	@ls -lh $(DIST_DIR)/$(APP_NAME) $(DIST_DIR)/$(RELEASE_ARCHIVE) $(DIST_DIR)/SHA256SUMS $(DIST_DIR)/SHA256SUMS-$(GOOS)-$(GOARCH).txt

release-mac: ## 在本地打包 macOS 双架构 Release（darwin/arm64 + darwin/amd64 .dmg 与 SHA256SUMS-darwin.txt）
	@if [ "$(GOOS)" != "darwin" ]; then \
		echo "错误: release-mac 仅支持在 macOS 上执行"; \
		exit 1; \
	fi
	@rm -rf $(DIST_DIR)/.stage-mac $(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-*.dmg $(DIST_DIR)/SHA256SUMS-darwin.txt
	@mkdir -p $(DIST_DIR)/.stage-mac
	@for arch in arm64 amd64; do \
		echo "==> Building darwin/$$arch..."; \
		stage="$(DIST_DIR)/.stage-mac/darwin-$$arch"; \
		mkdir -p "$$stage/$(APP_NAME).app/Contents/MacOS" "$$stage/$(APP_NAME).app/Contents/Resources"; \
		CGO_ENABLED=1 GOOS=darwin GOARCH="$$arch" $(GO) build $(RELEASE_BUILD_FLAGS) -o "$$stage/$(APP_NAME).app/Contents/MacOS/$(APP_NAME)" ./cmd/znote; \
		chmod +x "$$stage/$(APP_NAME).app/Contents/MacOS/$(APP_NAME)"; \
		cp assets/icon/AppIcon.icns "$$stage/$(APP_NAME).app/Contents/Resources/AppIcon.icns"; \
		cp internal/fonts/assets/LICENSE.txt "$$stage/$(APP_NAME).app/Contents/Resources/LICENSE-MapleMono.txt"; \
		printf '%s\n' \
			'<?xml version="1.0" encoding="UTF-8"?>' \
			'<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
			'<plist version="1.0">' \
			'<dict>' \
			'	<key>CFBundleDevelopmentRegion</key>' \
			'	<string>zh_CN</string>' \
			'	<key>CFBundleDisplayName</key>' \
			'	<string>znote</string>' \
			'	<key>CFBundleExecutable</key>' \
			'	<string>$(APP_NAME)</string>' \
			'	<key>CFBundleIconFile</key>' \
			'	<string>AppIcon</string>' \
			'	<key>CFBundleIdentifier</key>' \
			'	<string>com.left56.znote</string>' \
			'	<key>CFBundleInfoDictionaryVersion</key>' \
			'	<string>6.0</string>' \
			'	<key>CFBundleName</key>' \
			'	<string>znote</string>' \
			'	<key>CFBundlePackageType</key>' \
			'	<string>APPL</string>' \
			'	<key>CFBundleShortVersionString</key>' \
			'	<string>$(PLIST_VERSION)</string>' \
			'	<key>CFBundleVersion</key>' \
			'	<string>$(PLIST_VERSION)</string>' \
			'	<key>LSMinimumSystemVersion</key>' \
			'	<string>12.0</string>' \
			'	<key>NSHighResolutionCapable</key>' \
			'	<true/>' \
			'	<key>NSSupportsAutomaticGraphicsSwitching</key>' \
			'	<true/>' \
			'</dict>' \
			'</plist>' > "$$stage/$(APP_NAME).app/Contents/Info.plist"; \
		if command -v codesign >/dev/null 2>&1; then \
			codesign --force --sign - "$$stage/$(APP_NAME).app" 2>/dev/null || echo "警告: ad-hoc codesign 未成功，跳过签名"; \
		fi; \
		ln -s /Applications "$$stage/Applications"; \
		hdiutil create -volname "$(APP_NAME)" -srcfolder "$$stage" -ov -format UDZO "$(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-$$arch.dmg"; \
	done
	@rm -rf $(DIST_DIR)/.stage-mac
	@cd $(DIST_DIR) && shasum -a 256 $(APP_NAME)-$(VERSION)-darwin-arm64.dmg $(APP_NAME)-$(VERSION)-darwin-amd64.dmg > SHA256SUMS-darwin.txt
	@ls -lh $(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-arm64.dmg $(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-amd64.dmg $(DIST_DIR)/SHA256SUMS-darwin.txt

release-upload-mac: release-mac ## 在本地打包 macOS 双架构 Release 并上传到 GitHub Release（配合 CI 的 Linux/Windows 包）
	@if [ "$(GOOS)" != "darwin" ]; then \
		echo "错误: release-upload-mac 仅支持在 macOS 上执行"; \
		exit 1; \
	fi
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "错误: 未检测到 GitHub CLI (gh)，请先运行 brew install gh && gh auth login"; \
		exit 1; \
	fi
	@if [ -z "$(VERSION)" ] || [ "$(VERSION)" = "dev" ]; then \
		echo "错误: 请通过 VERSION=vX.Y.Z 指定发布标签（例如 make release-upload-mac VERSION=v0.1.0）"; \
		exit 1; \
	fi
	@if gh release view "$(VERSION)" >/dev/null 2>&1; then \
		echo "向已有 Release $(VERSION) 上传 macOS 构建产物..."; \
		gh release upload "$(VERSION)" \
			"$(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-arm64.dmg" \
			"$(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-amd64.dmg" \
			"$(DIST_DIR)/SHA256SUMS-darwin.txt" --clobber; \
	else \
		echo "创建草稿 Release $(VERSION) 并上传 macOS 构建产物..."; \
		gh release create "$(VERSION)" \
			"$(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-arm64.dmg" \
			"$(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-amd64.dmg" \
			"$(DIST_DIR)/SHA256SUMS-darwin.txt" \
			--draft --title "$(VERSION)" --generate-notes; \
	fi
	@if [ "$(PUBLISH)" = "1" ]; then \
		echo "取消草稿状态并正式发布 Release $(VERSION)..."; \
		gh release edit "$(VERSION)" --draft=false; \
	fi

release-all: ## 本地打包全部 6 平台 Release（macOS .dmg + Linux .tar.gz + Windows .zip）
	@rm -rf $(DIST_DIR)/.stage $(DIST_DIR)/$(APP_NAME)-$(VERSION)-*.dmg $(DIST_DIR)/$(APP_NAME)-$(VERSION)-*.tar.gz $(DIST_DIR)/$(APP_NAME)-$(VERSION)-*.zip $(DIST_DIR)/SHA256SUMS.txt
	@mkdir -p $(DIST_DIR)/.stage
	@if [ "$(GOOS)" = "darwin" ]; then \
		for arch in arm64 amd64; do \
			echo "==> Building darwin/$$arch..."; \
			stage="$(DIST_DIR)/.stage/darwin-$$arch"; \
			mkdir -p "$$stage/$(APP_NAME).app/Contents/MacOS" "$$stage/$(APP_NAME).app/Contents/Resources"; \
			CGO_ENABLED=1 GOOS=darwin GOARCH="$$arch" $(GO) build $(RELEASE_BUILD_FLAGS) -o "$$stage/$(APP_NAME).app/Contents/MacOS/$(APP_NAME)" ./cmd/znote; \
			chmod +x "$$stage/$(APP_NAME).app/Contents/MacOS/$(APP_NAME)"; \
			cp assets/icon/AppIcon.icns "$$stage/$(APP_NAME).app/Contents/Resources/AppIcon.icns"; \
			cp internal/fonts/assets/LICENSE.txt "$$stage/$(APP_NAME).app/Contents/Resources/LICENSE-MapleMono.txt"; \
			printf '%s\n' \
				'<?xml version="1.0" encoding="UTF-8"?>' \
				'<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
				'<plist version="1.0">' \
				'<dict>' \
				'	<key>CFBundleDevelopmentRegion</key>' \
				'	<string>zh_CN</string>' \
				'	<key>CFBundleDisplayName</key>' \
				'	<string>znote</string>' \
				'	<key>CFBundleExecutable</key>' \
				'	<string>$(APP_NAME)</string>' \
				'	<key>CFBundleIconFile</key>' \
				'	<string>AppIcon</string>' \
				'	<key>CFBundleIdentifier</key>' \
				'	<string>com.left56.znote</string>' \
				'	<key>CFBundleInfoDictionaryVersion</key>' \
				'	<string>6.0</string>' \
				'	<key>CFBundleName</key>' \
				'	<string>znote</string>' \
				'	<key>CFBundlePackageType</key>' \
				'	<string>APPL</string>' \
				'	<key>CFBundleShortVersionString</key>' \
				'	<string>$(PLIST_VERSION)</string>' \
				'	<key>CFBundleVersion</key>' \
				'	<string>$(PLIST_VERSION)</string>' \
				'	<key>LSMinimumSystemVersion</key>' \
				'	<string>12.0</string>' \
				'	<key>NSHighResolutionCapable</key>' \
				'	<true/>' \
				'	<key>NSSupportsAutomaticGraphicsSwitching</key>' \
				'	<true/>' \
				'</dict>' \
				'</plist>' > "$$stage/$(APP_NAME).app/Contents/Info.plist"; \
			if command -v codesign >/dev/null 2>&1; then \
				codesign --force --sign - "$$stage/$(APP_NAME).app" 2>/dev/null || echo "警告: ad-hoc codesign 未成功，跳过签名"; \
			fi; \
			ln -s /Applications "$$stage/Applications"; \
			hdiutil create -volname "$(APP_NAME)" -srcfolder "$$stage" -ov -format UDZO "$(DIST_DIR)/$(APP_NAME)-$(VERSION)-darwin-$$arch.dmg"; \
		done; \
	else \
		echo "当前宿主机非 macOS，跳过 darwin 构建"; \
	fi
	@for arch in amd64 arm64; do \
		echo "==> Building linux/$$arch..."; \
		stem="$(APP_NAME)-$(VERSION)-linux-$$arch"; \
		stage="$(DIST_DIR)/.stage/$$stem"; \
		mkdir -p "$$stage"; \
		CGO_ENABLED=0 GOOS=linux GOARCH="$$arch" $(GO) build $(RELEASE_BUILD_FLAGS) -o "$$stage/$(APP_NAME)" ./cmd/znote; \
		cp assets/icon/znote.png "$$stage/znote.png"; \
		cp README.md "$$stage/README.md"; \
		cp internal/fonts/assets/LICENSE.txt "$$stage/LICENSE-MapleMono.txt"; \
		tar -czf "$(DIST_DIR)/$$stem.tar.gz" -C "$(DIST_DIR)/.stage" "$$stem"; \
	done
	@for arch in amd64 arm64; do \
		echo "==> Building windows/$$arch..."; \
		stem="$(APP_NAME)-$(VERSION)-windows-$$arch"; \
		stage="$(DIST_DIR)/.stage/$$stem"; \
		mkdir -p "$$stage"; \
		CGO_ENABLED=0 GOOS=windows GOARCH="$$arch" $(GO) build -trimpath -ldflags="-s -w -H=windowsgui" -o "$$stage/$(APP_NAME).exe" ./cmd/znote; \
		cp assets/icon/znote.ico "$$stage/znote.ico"; \
		cp README.md "$$stage/README.md"; \
		cp internal/fonts/assets/LICENSE.txt "$$stage/LICENSE-MapleMono.txt"; \
		(cd "$(DIST_DIR)/.stage" && zip -qr "../$$stem.zip" "$$stem"); \
	done
	@rm -rf $(DIST_DIR)/.stage
	@cd $(DIST_DIR) && { \
		set --; \
		for f in $(APP_NAME)-$(VERSION)-*.dmg $(APP_NAME)-$(VERSION)-*.tar.gz $(APP_NAME)-$(VERSION)-*.zip; do \
			if [ -f "$$f" ]; then set -- "$$@" "$$f"; fi; \
		done; \
		if [ "$$#" -eq 0 ]; then echo "错误: 未生成任何发布包"; exit 1; fi; \
		shasum -a 256 "$$@" > SHA256SUMS.txt; \
		ls -lh "$$@" SHA256SUMS.txt; \
	}

release-upload-all: release-all ## 本地打包全 6 平台并上传到 GitHub Release（默认直接发布，DRAFT=1 设为草稿）
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "错误: 未检测到 GitHub CLI (gh)，请先运行 brew install gh && gh auth login"; \
		exit 1; \
	fi
	@if [ -z "$(VERSION)" ] || [ "$(VERSION)" = "dev" ]; then \
		echo "错误: 请通过 VERSION=vX.Y.Z 指定发布标签（例如 make release-upload-all VERSION=v0.1.0）"; \
		exit 1; \
	fi
	@set --; \
	for f in $(DIST_DIR)/$(APP_NAME)-$(VERSION)-*.dmg $(DIST_DIR)/$(APP_NAME)-$(VERSION)-*.tar.gz $(DIST_DIR)/$(APP_NAME)-$(VERSION)-*.zip; do \
		if [ -f "$$f" ]; then set -- "$$@" "$$f"; fi; \
	done; \
	if [ -f "$(DIST_DIR)/SHA256SUMS.txt" ]; then set -- "$$@" "$(DIST_DIR)/SHA256SUMS.txt"; fi; \
	if gh release view "$(VERSION)" >/dev/null 2>&1; then \
		echo "向已有 Release $(VERSION) 上传全平台构建产物..."; \
		gh release upload "$(VERSION)" "$$@" --clobber; \
	else \
		draft_flag=""; \
		if [ "$(DRAFT)" = "1" ]; then draft_flag="--draft"; fi; \
		echo "创建 Release $(VERSION) 并上传全平台构建产物..."; \
		gh release create "$(VERSION)" "$$@" \
			$$draft_flag --title "$(VERSION)" --generate-notes; \
	fi

##@ 运行应用

run: build ## 编译并运行开发版主应用（默认数据目录 ~/.znote）
	./$(BIN_DIR)/$(APP_NAME) $(RUN_FLAGS)

run-test: build-test ## 编译并运行隔离测试应用（默认使用 .znote-data 目录）
	./$(BIN_DIR)/$(APP_NAME)-test $(TEST_RUN_FLAGS)

run-release: release-bin ## 编译并运行 Release 二进制
	./$(DIST_DIR)/$(APP_NAME) $(RUN_FLAGS)

open-app: release-app ## 在 macOS 上启动 dist/znote.app
	@if [ "$(GOOS)" != "darwin" ]; then \
		echo "open-app 仅支持 macOS"; \
		exit 1; \
	fi
	open $(RELEASE_APP)

##@ 测试与性能基准

test: ## 运行全部单元与集成测试（详细输出）
	$(GO_ENV) $(GO) test -v $(TEST_PKG)

test-short: ## 运行全部测试（简洁输出）
	$(GO_ENV) $(GO) test $(TEST_PKG)

test-race: ## 使用竞态检测器运行全部测试
	$(GO_ENV) $(GO) test -race $(TEST_PKG)

cover: ## 生成测试覆盖率报告 (coverage.out / coverage.html)
	$(GO_ENV) $(GO) test -coverprofile=coverage.out $(TEST_PKG)
	$(GO) tool cover -func=coverage.out | tail -n 1
	$(GO) tool cover -html=coverage.out -o coverage.html

screenshots: build-screenshot ## 重新生成 Metal 离屏渲染截图
	./$(BIN_DIR)/screenshot-gen

##@ 代码检查与清理

fmt: ## 使用 gofmt 格式化 Go 代码
	gofmt -w cmd internal

vet: ## 运行 go vet 静态检查
	$(GO_ENV) $(GO) vet ./...

check: vet test-race ## 执行格式检查、go vet 与竞态测试
	@unformatted="$$(gofmt -l cmd internal)"; \
	if [ -n "$$unformatted" ]; then \
		echo "以下文件尚未格式化 (请运行 make fmt):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

clean: ## 清理构建产物与覆盖率报告 (bin/ dist/ coverage.*)
	rm -rf $(BIN_DIR) $(DIST_DIR) coverage.out coverage.html

clean-data: ## 清理本地隔离测试数据目录 (.znote-data/)
	rm -rf .znote-data
