package main

import (
	"image"
	"math"
)

func (block *Block) EdgeDistance(img image.Image) float64 {
	cX, cY := imgCenter(img)
	bX, bY := block.Center()

	dX := bX - cX
	dY := bY - cY
	dist := math.Sqrt(dX*dX + dY*dY)
	maxDist := imgMaxDistance(img)

	proximity := dist / maxDist

	return proximity
}

func imgCenter(img image.Image) (float64, float64) {
	area := img.Bounds()

	cX := float64(area.Min.X+area.Max.X) / 2.0
	cY := float64(area.Min.Y+area.Max.Y) / 2.0

	return cX, cY
}

func imgMaxDistance(img image.Image) float64 {
	w := float64(img.Bounds().Dx())
	h := float64(img.Bounds().Dy())
	return math.Sqrt((w/2.0)*(w/2.0) + (h/2.0)*(h/2.0))
}
