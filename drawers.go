package main

import (
	"image"
	"image/color"
	"image/draw"
	"sort"
)

func DrawBlockGridExpanded(src image.Image, blocks []Block) image.Image {
	bounds := src.Bounds()
	srcW := bounds.Max.X - bounds.Min.X
	srcH := bounds.Max.Y - bounds.Min.Y

	// Собираем координаты границ (X1/Y1 — уже не включены в блок, поэтому без +1)
	xBorders := uniqueSorted(collectCoords(blocks, true), srcW)
	yBorders := uniqueSorted(collectCoords(blocks, false), srcH)

	dstW := srcW + len(xBorders)
	dstH := srcH + len(yBorders)

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))

	// Таблицы маппинга: srcX -> dstX, srcY -> dstY
	srcToDstX, dstToSrcX := buildMaps(srcW, xBorders)
	srcToDstY, dstToSrcY := buildMaps(srcH, yBorders)

	// Множества dstX и dstY, которые являются линиями границ
	borderDstX := make(map[int]struct{})
	borderDstY := make(map[int]struct{})
	for _, bx := range xBorders {
		if bx < srcW {
			borderDstX[srcToDstX[bx]-1] = struct{}{} // вставленный столбец стоит перед bx
		}
	}
	for _, by := range yBorders {
		if by < srcH {
			borderDstY[srcToDstY[by]-1] = struct{}{}
		}
	}

	// Определяем, лежит ли srcX внутри хотя бы одного блока
	inBlockX := make([]bool, srcW)
	inBlockY := make([]bool, srcH)
	for _, b := range blocks {
		for x := b.X0; x < b.X1 && x < srcW; x++ {
			inBlockX[x] = true
		}
		for y := b.Y0; y < b.Y1 && y < srcH; y++ {
			inBlockY[y] = true
		}
	}

	gridColor := color.RGBA{R: 255, G: 0, B: 0, A: 255}

	for dstY := 0; dstY < dstH; dstY++ {
		for dstX := 0; dstX < dstW; dstX++ {
			_, isBorderX := borderDstX[dstX]
			_, isBorderY := borderDstY[dstY]

			srcX := dstToSrcX[dstX]
			srcY := dstToSrcY[dstY]

			// Пиксель является границей хотя бы одного блока,
			// который проходит через эту строку/столбец
			onBorder := false
			if isBorderX && inBlockY[srcY] {
				onBorder = true
			}
			if isBorderY && inBlockX[srcX] {
				onBorder = true
			}

			if onBorder {
				dst.SetRGBA(dstX, dstY, gridColor)
			} else {
				// Копируем пиксель из src (для вставленных столбцов вне блоков
				// srcX/srcY укажут на ближайший пиксель — nearest neighbor)
				dst.Set(dstX, dstY, src.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
			}
		}
	}

	return dst
}

func collectCoords(blocks []Block, horizontal bool) []int {
	set := make(map[int]struct{})
	for _, b := range blocks {
		if horizontal {
			set[b.X0] = struct{}{}
			set[b.X1] = struct{}{}
		} else {
			set[b.Y0] = struct{}{}
			set[b.Y1] = struct{}{}
		}
	}
	result := make([]int, 0, len(set))
	for k := range set {
		result = append(result, k)
	}
	return result
}

func uniqueSorted(vals []int, size int) []int {
	sort.Ints(vals)
	out := vals[:0]
	prev := -1
	for _, v := range vals {
		if v != prev && v >= 0 && v <= size {
			out = append(out, v)
			prev = v
		}
	}
	return out
}

// buildMaps возвращает:
//   - srcToDst: для каждого srcX -> dstX (пиксель контента)
//   - dstToSrc: для каждого dstX -> ближайший srcX (nearest neighbor для границ)
func buildMaps(srcSize int, borders []int) (srcToDst []int, dstToSrc []int) {
	borderSet := make(map[int]struct{}, len(borders))
	for _, b := range borders {
		borderSet[b] = struct{}{}
	}

	srcToDst = make([]int, srcSize)
	dstSize := srcSize + len(borders)
	dstToSrc = make([]int, dstSize)

	offset := 0
	dstIdx := 0
	for x := range srcSize {
		if _, isBorder := borderSet[x]; isBorder {
			// Вставленный столбец границы: nearest neighbor — текущий x
			dstToSrc[dstIdx] = x
			dstIdx++
			offset++
		}
		srcToDst[x] = dstIdx
		dstToSrc[dstIdx] = x
		dstIdx++
	}
	// Если последняя граница == srcSize (за последним пикселем)
	for dstIdx < dstSize {
		dstToSrc[dstIdx] = srcSize - 1
		dstIdx++
	}

	return srcToDst, dstToSrc
}

func OverlayBlocks(src image.Image, blocks []Block) image.Image {
	bounds := src.Bounds()

	// Создаём итоговое изображение RGBA
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Src)

	// Альфа наложения: 30 из 255 ≈ ~12% непрозрачности красного
	const alpha = 175

	for _, b := range blocks {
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
					R: uint8(255*srcA + float64(orig.R)*dstA),
					G: uint8(0*srcA + float64(orig.G)*dstA),
					B: uint8(0*srcA + float64(orig.B)*dstA),
					A: 255,
				}

				dst.SetRGBA(x, y, blended)
			}
		}
	}

	return dst
}
