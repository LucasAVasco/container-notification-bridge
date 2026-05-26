#!/bin/bash
#
# Build the container-notification-bridge binary for all supported architectures and save them to the './build/' directory

# Build the container-notification-bridge binary for the specified OS and architecture
#
# $1: architecture
# $2: output file path (must be absolute)
build() {
	local arch="$1"
	local output="$2"

	echo "Building $os/$arch and saving to $output"
	CGO_ENABLED=0 GOOS='linux' GOARCH="$arch" go build -o "$output" # cSpell: words GOARCH
}

mkdir -p build

for arch in amd64,x86_64 arm,armv7l arm64,aarch64; do # cSpell:words armv7l
	build "${arch%%,*}" "./build/container-notification-bridge-${arch##*,}"
done
