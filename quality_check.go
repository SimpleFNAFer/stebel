package main

import (
	"errors"
	"fmt"
	"math"
)

func CheckContainerMetrics(orig, container string) {
	origImg := ReadBMP(orig)
	containerImg := ReadBMP(container)

	origLums := make([]float64, origImg.Bounds().Dx()*origImg.Bounds().Dy())
	containerLums := make([]float64, containerImg.Bounds().Dx()*containerImg.Bounds().Dy())

	if len(origLums) != len(containerLums) {
		panic(errors.New("uncomparable containers"))
	}

	for i := range origLums {
		x := i / origImg.Bounds().Dx()
		y := i % origImg.Bounds().Dx()
		origLums[i] = LuminanceAtPixel(origImg, x, y)
		containerLums[i] = LuminanceAtPixel(containerImg, x, y)
	}

	mse, nmse, err := ComputeMSE_NMSE(origLums, containerLums)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Качество восприятия контейнера после скрытия ===")
	fmt.Printf("MSE:  %.12f кв. ед. яркости\n", mse)
	fmt.Printf("NMSE:  %.12f\n", nmse)
	fmt.Println()
}

func ComputeMSE_NMSE(a, b []float64) (mse, nmse float64, err error) {
	if len(a) != len(b) {
		return 0, 0, errors.New("arrays must have the same length")
	}
	if len(a) == 0 {
		return 0, 0, errors.New("arrays must not be empty")
	}

	diff := 0.
	power := 0.

	for i := range a {
		diff += math.Pow(a[i]-b[i], 2)
		power += math.Pow(a[i], 2)
	}

	mse = diff / float64(len(a))
	nmse = diff / power

	return mse, nmse, nil
}
