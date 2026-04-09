package main

import (
	"image"
	"image/color"
	"image/draw"
)

func OverlayBlocks(src image.Image, blocks []Block, mutated map[int]struct{}) image.Image {
	bounds := src.Bounds()

	// Создаём итоговое изображение RGBA
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Src)

	// Альфа наложения: 175 из 255 ≈ ~69% непрозрачности
	const alpha = 175

	for i, b := range blocks {
		// Если блок менялся - подсвечиваем чёрным,
		// Если нет - белым
		srcR := 255.
		srcG := 255.
		srcB := 255.
		if _, ok := mutated[i]; ok {
			srcR = 0.
			srcG = 0.
			srcB = 0.
		}

		for y := b.Y0; y < b.Y1; y++ {
			if y < bounds.Min.Y || y >= bounds.Max.Y {
				continue
			}

			for x := b.X0; x < b.X1; x++ {
				if x < bounds.Min.X || x >= bounds.Max.X {
					continue
				}

				// Читаем исходный пиксель
				orig := dst.RGBAAt(x, y)

				// Альфа-смешение: result = src_color * src_alpha + dst_color * (1 - src_alpha)
				// src_alpha = alpha / 255.0
				srcA := float64(alpha) / 255.0
				dstA := 1.0 - srcA

				blended := color.RGBA{
					R: uint8(srcR*srcA + float64(orig.R)*dstA),
					G: uint8(srcG*srcA + float64(orig.G)*dstA),
					B: uint8(srcB*srcA + float64(orig.B)*dstA),
					A: 255,
				}

				dst.SetRGBA(x, y, blended)
			}
		}
	}

	return dst
}
