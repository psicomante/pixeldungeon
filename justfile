# Go runs locally by default when `go=go`, or in Docker with `go=docker`.

go_image := "golang:1.27.4-bookworm"
go := "go"
docker := "docker run --rm -v '" + justfile_directory() + "':/src -w /src -v minideck-gocache:/root/.cache -v minideck-gomod:/go/pkg/mod"
go_cmd := if go == "go" { "go" } else { docker + " " + go_image + " go" }
run_cmd := if go == "go" { "" } else { docker + " " + go_image }
gofmt_cmd := if go == "go" { "gofmt" } else { docker + " " + go_image + " gofmt" }
dirs := "cmd tools"

# List available recipes
default:
    @just --list

# Run unit tests
test:
    {{go_cmd}} test -v ./...

# Run go vet for host and device (ARMv7)
vet:
    {{go_cmd}} vet ./...
    {{run_cmd}} env GOOS=linux GOARCH=arm GOARM=7 go vet ./...

# Format all Go files
fmt:
    {{gofmt_cmd}} -w {{dirs}}

# Run CI checks (fmt, vet, test)
check:
    @test -z "$({{gofmt_cmd}} -l {{dirs}})" || { echo "gofmt needed: just fmt"; exit 1; }
    just go={{go}} vet
    just go={{go}} test

# Regenerate app/icon.png
icon:
    {{go_cmd}} run tools/mkicon.go > app/icon.png

# Build ARMv7 binary and pack dist/pixeldungeon-<version>.zip
build version="1.0.0":
    ./scripts/build.sh {{version}}

# Remove build and dist directories
clean:
    rm -rf build dist
