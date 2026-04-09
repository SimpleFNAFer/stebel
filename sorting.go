package main

import (
	"cmp"
	"image"
	"slices"
)

const (
	blueW = 0.2
	lumW  = 0.7
	proxW = 0.1
)

func SortBlocks(img *image.RGBA, blocks []Block) {
	prioritites := make(map[Block]float64)

	bluesAvg := make([]float64, len(blocks))
	luminanciesStd := make([]float64, len(blocks))
	edgeDistances := make([]float64, len(blocks))

	for i, block := range blocks {
		bluesAvg[i] = block.BlueAvg(img)
		luminanciesStd[i] = block.LuminanceStd(img)
		edgeDistances[i] = block.EdgeDistance(img)
	}

	normalizeWithMax(luminanciesStd, maxLumStd)
	normalizeWithMax(bluesAvg, maxBlueValue)

	for i, block := range blocks {
		prioritites[block] = blueW*bluesAvg[i] + lumW*luminanciesStd[i] + proxW*edgeDistances[i]
	}

	slices.SortStableFunc(blocks, func(a, b Block) int {
		return cmp.Compare(prioritites[b], prioritites[a])
	})
}
