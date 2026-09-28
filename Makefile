BINARY ?= ut
PKG := ./cmd

GO ?= go
GOFLAGS ?=

GO_LDFLAGS ?= -s -w

.PHONY: all build build-local build-linux-amd64 build-linux-arm64 push_myfiles clean test fmt vet run-json run-json-post

all: build

# kite 节点部署按 uname -m 从本仓库 raw 地址拉 ut_linux_amd64 / ut_linux_arm64，两份都要提交
build: build-local build-linux-amd64 build-linux-arm64

build-local:
	$(GO) build $(GOFLAGS) -o $(BINARY) $(PKG)

build-linux-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -trimpath -ldflags "$(GO_LDFLAGS)" -o $(BINARY)_linux_amd64 $(PKG)

build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS) -trimpath -ldflags "$(GO_LDFLAGS)" -o $(BINARY)_linux_arm64 $(PKG)

MYFILES_DIR ?= ../../myfiles
LINUX_BINARIES := $(BINARY)_linux_amd64 $(BINARY)_linux_arm64

# 编译两个架构并推送到两处：kite 节点部署优先从本仓库 raw 地址下载，失败才回退 myfiles，
# 两边必须是同一份。只提交这两个二进制，不会带上工作区里其他改动；二进制没变化时跳过提交
push_myfiles: build-linux-amd64 build-linux-arm64
	git diff --quiet HEAD -- $(LINUX_BINARIES) || git commit -m "update $(LINUX_BINARIES)" -- $(LINUX_BINARIES)
	git pull --rebase --autostash && git push
	cd $(MYFILES_DIR) && git pull --rebase
	cp $(LINUX_BINARIES) $(MYFILES_DIR)/
	cd $(MYFILES_DIR) && git add $(LINUX_BINARIES) && \
		(git diff --cached --quiet -- $(LINUX_BINARIES) || git commit -m "update $(LINUX_BINARIES)" -- $(LINUX_BINARIES)) && \
		git push

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

clean:
	rm -f $(BINARY) $(BINARY)_linux_amd64 $(BINARY)_linux_arm64

run-json:
	./$(BINARY) -json -m 4 -f 0

# Example: make run-json-post URL=https://example.com/endpoint
run-json-post:
	@if [ -z "$(URL)" ]; then echo "URL is required: make run-json-post URL=https://example.com/endpoint"; exit 2; fi
	./$(BINARY) -json -m 4 -f 0 -url $(URL)
