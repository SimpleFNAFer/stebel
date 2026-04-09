package main

import (
	"cmp"
	"fmt"
	"image"
	"math"
	"slices"
)

const bestBlocksMultiplier = 4

func Blocks(img image.Image, data []byte) ([]Block, error) {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	n := len(data) * 8

	err := validateContainerAndDWM(n, w, h)
	if err != nil {
		return nil, err
	}

	fmt.Printf("=== Разбиение на блоки ===\n")
	fmt.Printf("Минимально необходимое кол-во блоков: %d\n", n)
	fmt.Printf("Оптимальное кол-во блоков: %d\n", n*bestBlocksMultiplier)
	fmt.Println()

	bW, bH := bWAndbH(n, w, h)

	return splitImg(img, bW, bH), nil
}

func validateContainerAndDWM(n, w, h int) error {
	switch {
	case w == 0 || h == 0:
		return errEmptyContainer
	case n == 0:
		return errEmptyDWM
	case n > w*h:
		return errImgTooSmal(w*h, n)

	default:
		return nil
	}
}

func errImgTooSmal(gotPixels, minPixels int) error {
	return fmt.Errorf(
		"изображение слишком мало для вмещения ЦВЗ: %d пикселей, требуется не менее %d пикселей",
		gotPixels, minPixels,
	)
}

var (
	errEmptyContainer = fmt.Errorf("контейнер имеет нулевые размеры")
	errEmptyDWM       = fmt.Errorf("ЦВЗ пуст")
)

func bWAndbH(n, w, h int) (int, int) {
	bestBlocksNum := n * bestBlocksMultiplier
	wDs := divisors(w)
	hDs := divisors(h)

	combinations := make([][2]int, len(wDs)*len(hDs))

	for i, wD := range wDs {
		for j, hD := range hDs {
			combinations[i*len(hDs)+j] = [2]int{wD, hD}
		}
	}

	combinationsSortFunc := sortFuncForDivisorsCombinations(bestBlocksNum, w, h)
	slices.SortStableFunc(combinations, combinationsSortFunc)

	fmt.Println("Топ 12 комбинаций разбиения")

	for i := range 12 {
		fmt.Printf(
			"Комбинация %d, кол-во блоков %d, ширина блока %d, высота блока: %d\n",
			i,
			(w/combinations[i][0])*(h/combinations[i][1]),
			combinations[i][0],
			combinations[i][1],
		)
	}

	bW := combinations[0][0]
	bH := combinations[0][1]

	return bW, bH
}

func divisors(num int) []int {
	res := []int{}

	for d := 1; float64(d) <= math.Sqrt(float64(num)); d++ {
		if num%d == 0 {
			res = append(res, d)
			if d != num/d {
				res = append(res, num/d)
			}
		}
	}

	return res
}

func sortFuncForDivisorsCombinations(best, w, h int) func([2]int, [2]int) int {
	return func(a, b [2]int) int {
		aBlocksNum := (w / a[0]) * (h / a[1])
		bBlocksNum := (w / b[0]) * (h / b[1])
		aDistance := math.Abs(float64(aBlocksNum - best))
		bDistance := math.Abs(float64(bBlocksNum - best))

		if aDistance != bDistance {
			return cmp.Compare(aDistance, bDistance)
		}

		aSquareness := math.Abs(float64(a[0] - a[1]))
		bSquareness := math.Abs(float64(b[0] - b[1]))

		return cmp.Compare(aSquareness, bSquareness)
	}
}

func splitImg(img image.Image, bW, bH int) []Block {
	blocksNum := (img.Bounds().Dx() / bW) * (img.Bounds().Dy() / bH)
	fmt.Printf("Ширина блока: %d, Высота блока: %d, Кол-во блоков: %d\n\n", bW, bH, blocksNum)
	blocks := make([]Block, blocksNum)
	i := 0

	for x := 0; x < img.Bounds().Dx(); x += bW {
		for y := 0; y < img.Bounds().Dy(); y += bH {
			blocks[i] = Block{
				X0: x,
				X1: x + bW,
				Y0: y,
				Y1: y + bH,
			}
			i++
		}
	}

	return blocks
}
