APP := writeit
BUILD_DIR := bin

TEST_EXCLUDE := /pkg/errs$$|/cmd(/|$$)

.PHONY: build run test fmt vet clean install

build:
	@reset
	go build -o $(BUILD_DIR)/$(APP) ./cmd

run:
	@reset
	go run ./cmd

test:
	@reset
	go test $$(go list ./... | grep -vE '$(TEST_EXCLUDE)')

fmt:
	@reset
	go fmt ./...

vet:
	@reset
	go vet ./...

clean:
	@reset
	rm -rf $(BUILD_DIR)

install: build
	install -Dm755 $(BUILD_DIR)/$(APP) $(HOME)/.local/bin/$(APP)
