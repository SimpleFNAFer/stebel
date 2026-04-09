package main

import (
	"fmt"
	"image"
)

func (block *Block) CountLSB(img *image.RGBA) uint8 {
	var xor uint8
	minX := img.Rect.Min.X
	minY := img.Rect.Min.Y

	for y := block.Y0; y < block.Y1; y++ {
		rowOff := (y - minY) * img.Stride
		for x := block.X0; x < block.X1; x++ {
			off := rowOff + (x-minX)*4
			xor ^= img.Pix[off+2] & 0x01
		}
	}

	return xor
}

func FlipLSB(img *image.RGBA, x, y int) error {
	bounds := img.Bounds()

	if x < bounds.Min.X || x >= bounds.Max.X ||
		y < bounds.Min.Y || y >= bounds.Max.Y {
		return fmt.Errorf(
			"координаты (%d, %d) выходят за пределы изображения %v",
			x, y, bounds,
		)
	}

	off := (y-img.Rect.Min.Y)*img.Stride + (x-img.Rect.Min.X)*4
	img.Pix[off+2] ^= 0x01
	return nil
}
