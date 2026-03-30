.PHONY: build run tidy clean

# Binary output
BIN := harbr-tui

build:
	go build -o $(BIN) ./cmd/harbr-tui

run:
	go run ./cmd/harbr-tui

tidy:
	go mod tidy

clean:
	rm -f $(BIN)

# Install dependencies
deps:
	go get github.com/charmbracelet/bubbletea@v0.27.0
	go get github.com/charmbracelet/lipgloss@v0.13.0
	go get github.com/charmbracelet/bubbles@v0.20.0
	go get github.com/BurntSushi/toml@v1.4.0
	go mod tidy
