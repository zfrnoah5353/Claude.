//go:build !windows

package main

import "image"

func loadIcon(path string) image.Image { return nil }
