# imgutils-resize

[![Go Reference](https://pkg.go.dev/badge/github.com/imgutils-org/imgutils-resize.svg)](https://pkg.go.dev/github.com/imgutils-org/imgutils-resize)
[![Go Report Card](https://goreportcard.com/badge/github.com/imgutils-org/imgutils-resize)](https://goreportcard.com/report/github.com/imgutils-org/imgutils-resize)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A powerful Go library for resizing images with multiple interpolation algorithms. Part of the [imgutils](https://github.com/imgutils-org) collection.

## Features

- Multiple interpolation methods (NearestNeighbor, Bilinear, CatmullRom)
- Resize to exact dimensions or maintain aspect ratio
- Resize by width, height, or fit within bounds
- High-quality output with configurable algorithms
- File-based and in-memory operations

## Installation

```bash
go get github.com/imgutils-org/imgutils-resize
```

## Quick Start

```go
package main

import (
    "image"
    "log"
    "os"

    "github.com/imgutils-org/imgutils-resize"
)

func main() {
    // Open image
    file, _ := os.Open("input.jpg")
    defer file.Close()
    src, _, _ := image.Decode(file)

    // Resize to 800px width, maintaining aspect ratio
    resized := resize.ResizeToWidth(src, 800)

    // Save result
    out, _ := os.Create("output.jpg")
    defer out.Close()
    resize.SaveJPEG(resized, out, 85)
}
```

## Usage Examples

### Resize with Aspect Ratio

```go
// Resize to specific width, height calculated automatically
resized := resize.ResizeToWidth(src, 800)

// Resize to specific height, width calculated automatically
resized := resize.ResizeToHeight(src, 600)

// Fit within bounds (useful for thumbnails)
resized := resize.ResizeToFit(src, 1920, 1080)
```

### Exact Dimensions

```go
// Resize to exact dimensions (may distort image)
resized := resize.ResizeExact(src, 800, 600)
```

### Custom Options

```go
opts := resize.Options{
    Width:         1200,
    Height:        800,
    MaintainRatio: true,
    Interpolation: resize.CatmullRom, // Highest quality
}

resized := resize.Resize(src, opts)
```

### Interpolation Methods

```go
// Fastest, but lower quality (good for pixel art)
opts := resize.Options{
    Width:         800,
    Interpolation: resize.NearestNeighbor,
}

// Balanced quality and performance
opts := resize.Options{
    Width:         800,
    Interpolation: resize.Bilinear,
}

// Highest quality (default)
opts := resize.Options{
    Width:         800,
    Interpolation: resize.CatmullRom,
}
```

### Resize from File

```go
resized, err := resize.ResizeFromFile("photo.jpg", resize.Options{
    Width:         1920,
    MaintainRatio: true,
})
if err != nil {
    log.Fatal(err)
}
```

## API Reference

### Types

#### Interpolation

```go
type Interpolation int

const (
    NearestNeighbor Interpolation = iota // Fastest, blocky results
    Bilinear                              // Good balance
    CatmullRom                            // Highest quality
)
```

#### Options

```go
type Options struct {
    Width         int           // Target width
    Height        int           // Target height
    Interpolation Interpolation // Algorithm to use
    MaintainRatio bool          // Preserve aspect ratio
}
```

### Functions

| Function | Description |
|----------|-------------|
| `Resize(src, opts)` | Resize with full control via options |
| `ResizeToWidth(src, width)` | Resize to width, maintain aspect ratio |
| `ResizeToHeight(src, height)` | Resize to height, maintain aspect ratio |
| `ResizeToFit(src, maxW, maxH)` | Fit within bounds, maintain aspect ratio |
| `ResizeExact(src, w, h)` | Resize to exact dimensions |
| `ResizeFromFile(path, opts)` | Load and resize from file |
| `SaveJPEG(img, w, quality)` | Save as JPEG |
| `SavePNG(img, w)` | Save as PNG |

## Interpolation Comparison

| Method | Quality | Speed | Best For |
|--------|---------|-------|----------|
| NearestNeighbor | Low | Fastest | Pixel art, icons |
| Bilinear | Medium | Fast | General use |
| CatmullRom | High | Slower | Photos, detailed images |

## Requirements

- Go 1.16 or later

## Related Packages

- [imgutils-thumbnail](https://github.com/imgutils-org/imgutils-thumbnail) - Quick thumbnail generation
- [imgutils-crop](https://github.com/imgutils-org/imgutils-crop) - Image cropping
- [imgutils-sdk](https://github.com/imgutils-org/imgutils-sdk) - Unified SDK

## License

MIT License - see [LICENSE](LICENSE) for details.
