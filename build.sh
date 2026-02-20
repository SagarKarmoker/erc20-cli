#!/bin/bash

# Build script for erc20-cli - creates binaries for multiple platforms

set -e

VERSION=${1:-"1.0.0"}
BUILD_DIR="build"
BINARY_NAME="erc20-cli"

# Create build directory
mkdir -p $BUILD_DIR

# List of platforms to build for
PLATFORMS=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
)

echo "Building erc20-cli v${VERSION} for multiple platforms..."
echo ""

for PLATFORM in "${PLATFORMS[@]}"; do
    PLATFORM_SPLIT=(${PLATFORM//\// })
    GOOS=${PLATFORM_SPLIT[0]}
    GOARCH=${PLATFORM_SPLIT[1]}
    
    OUTPUT_NAME="${BINARY_NAME}"
    if [ $GOOS = "windows" ]; then
        OUTPUT_NAME+='.exe'
    fi
    
    OUTPUT_PATH="${BUILD_DIR}/${BINARY_NAME}-${GOOS}-${GOARCH}-v${VERSION}"
    if [ $GOOS = "windows" ]; then
        OUTPUT_PATH+=".exe"
    fi
    
    echo "Building for ${GOOS}/${GOARCH}..."
    env GOOS=$GOOS GOARCH=$GOARCH go build -ldflags="-s -w" -o $OUTPUT_PATH .
    
    if [ $? -ne 0 ]; then
        echo "Error building for ${GOOS}/${GOARCH}"
        exit 1
    fi
    
    echo "✓ Built: ${OUTPUT_PATH}"
    echo ""
done

echo "All builds completed successfully!"
echo "Binaries are in the ${BUILD_DIR}/ directory"
