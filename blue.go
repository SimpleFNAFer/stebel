package main

import "image"

const maxBlueValue = 255.

func (block *Block) BlueAvg(img *image.RGBA) float64 {
	blues := make([]float64, block.S())
	i := 0

	for x := block.X0; x < block.X1; x++ {
		for y := block.Y0; y < block.Y1; y++ {
			blues[i] = BlueAtPixel(img, x, y)
			i++
		}
	}

	return avg(blues)
}

func BlueAtPixel(img image.Image, x, y int) float64 {
	_, _, b, _ := img.At(x, y).RGBA()
	b >>= 8
	return float64(b)
}
