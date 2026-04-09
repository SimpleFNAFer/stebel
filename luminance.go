package main

import (
	"image"
)

const (
	redLumW   = 0.299
	greenLumW = 0.587
	blueLumW  = 0.114

	maxLumStd = 127.5
)

func (block *Block) LuminanceStd(img *image.RGBA) float64 {
	luminancies := make([]float64, block.S())
	i := 0

	for x := block.X0; x < block.X1; x++ {
		for y := block.Y0; y < block.Y1; y++ {
			luminancies[i] = LuminanceAtPixel(img, x, y)
			i++
		}
	}

	return welford(luminancies)
}

func LuminanceAtPixel(img *image.RGBA, x, y int) float64 {
	c := img.RGBAAt(x, y)
	return float64(c.R)*redLumW + float64(c.G)*greenLumW + float64(c.B)*blueLumW
}
