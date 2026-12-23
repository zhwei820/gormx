#!/bin/bash

# Function to check if a command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to install Go tool if not present
install_go_tool() {
    local tool_name=$1
    local install_path=$2
    
    if ! command_exists "$tool_name"; then
        echo "Installing $tool_name..."
        go install "$install_path@latest"
    fi
}

# Function to install golangci-lint if not present
install_golangci_lint() {
    if ! command_exists "golangci-lint"; then
        echo "Installing golangci-lint..."
        curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.1.6
    fi
}

# Install required tools if they don't exist
install_go_tool "gci" "github.com/daixiang0/gci"
install_go_tool "gofumpt" "mvdan.cc/gofumpt"
install_golangci_lint

echo "Formatting imports with gci (excluding vendor)..."

find . -type f -name '*.go' -not -path './vendor/*' | xargs gci write -s standard -s default -s localmodule || true

gofumpt -l -w . || true

golangci-lint run -c .golangci.yaml ./...
