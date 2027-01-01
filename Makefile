# 検証の入口。人もエージェントも CI も同じコマンドを使う。
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
GITLEAKS    := go run github.com/zricethezav/gitleaks/v8@v8.30.1
BASE_REF    ?= origin/main

# macOS(Homebrew)では tesseract / leptonica の場所を指定する
ifneq ($(shell command -v brew 2>/dev/null),)
export CGO_CPPFLAGS := -I$(shell brew --prefix)/include
export CGO_LDFLAGS  := -L$(shell brew --prefix)/lib
endif

.PHONY: setup proto fmt-check go-check web-check verify-fast audit secrets verify

setup:
	go mod download
	cd webapp && npm ci --ignore-scripts

proto:
	go build -o .tools/ google.golang.org/protobuf/cmd/protoc-gen-go google.golang.org/grpc/cmd/protoc-gen-go-grpc
	PATH="$(CURDIR)/.tools:$$PATH" protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative proto/greeter.proto

fmt-check:
	@out="$$(git ls-files '*.go' ':!*.pb.go' | xargs gofmt -l)"; \
	if [ -n "$$out" ]; then echo "gofmt が必要: $$out"; exit 1; fi

go-check: fmt-check docker-check
	go vet ./...
	go test ./...

# Dockerfile がパッケージの一部のファイルだけをビルドしていないか
docker-check:
	@if grep -nE '^RUN .*go build .*[.]go( |$$)' Dockerfile*; then echo 'go build はファイルではなくパッケージを指定する'; exit 1; fi

web-check:
	cd webapp && npm run typecheck && npm test

# 速い確認(ネットワーク不要)。作業の区切りごとに実行する
verify-fast: go-check web-check

audit:
	$(GOVULNCHECK) ./...
	cd webapp && npm audit

# ベースブランチ以降のコミットとステージ済みの差分だけを調べる
secrets:
	$(GITLEAKS) git --redact --no-banner --log-opts="$(BASE_REF)..HEAD" .
	$(GITLEAKS) git --redact --no-banner --staged .

# 完了の条件
verify: verify-fast audit secrets
	cd webapp && npm run build
