package main

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"slices"

	"golang.org/x/image/bmp"
)

type BMPInfo struct {
	Width      int32
	Height     int32
	ColorDepth uint16
	FileSize   uint32
}

func readBMPInfo(filename string) (*BMPInfo, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	signature := make([]byte, 2)
	if _, err := file.Read(signature); err != nil {
		return nil, err
	}
	if signature[0] != 'B' || signature[1] != 'M' {
		return nil, fmt.Errorf("файл не является BMP (сигнатура: %x %x)", signature[0], signature[1])
	}

	info := &BMPInfo{}

	if err := binary.Read(file, binary.LittleEndian, &info.FileSize); err != nil {
		return nil, err
	}

	skip := make([]byte, 8)
	if _, err := file.Read(skip); err != nil {
		return nil, err
	}

	var dibHeaderSize uint32
	if err := binary.Read(file, binary.LittleEndian, &dibHeaderSize); err != nil {
		return nil, err
	}

	if err := binary.Read(file, binary.LittleEndian, &info.Width); err != nil {
		return nil, err
	}

	if err := binary.Read(file, binary.LittleEndian, &info.Height); err != nil {
		return nil, err
	}
	if info.Height < 0 {
		info.Height = -info.Height
	}

	var planes uint16
	if err := binary.Read(file, binary.LittleEndian, &planes); err != nil {
		return nil, err
	}

	if err := binary.Read(file, binary.LittleEndian, &info.ColorDepth); err != nil {
		return nil, err
	}

	return info, nil
}

func PrintBMPInfo(filename string) error {
	info, err := readBMPInfo(filename)
	if err != nil {
		return err
	}

	fmt.Printf("=== Информация о BMP-контейнере: %s ===\n", filename)
	fmt.Printf("Ширина:        %d пикселей\n", info.Width)
	fmt.Printf("Высота:        %d пикселей\n", info.Height)
	fmt.Printf("Полный размер: %d пикселей\n", info.Width*info.Height)
	fmt.Printf("Глубина цвета: %d бит/пиксель\n", info.ColorDepth)
	fmt.Printf("Размер файла:  %d байт (%d бит)\n", info.FileSize, info.FileSize*8)
	fmt.Println()

	return nil
}

func PrintDWMSize(filename string) error {
	info, err := os.Stat(filename)
	if err != nil {
		return err
	}

	fmt.Printf("=== Информация о ЦВЗ: %s ===\n", filename)
	fmt.Printf("Размер файла:  %d байт (%d бит)\n", info.Size(), info.Size()*8)
	fmt.Println()

	return nil
}

func ReadBMP(path string) *image.RGBA {
	file, _ := os.Open(path)
	defer file.Close()

	img, _ := bmp.Decode(file)
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, bounds.Min, draw.Src)
	return rgba
}

func ReadDWM(path string) []byte {
	file, _ := os.ReadFile(path)
	return file
}

func SaveImg(img image.Image, path string) {
	file, _ := os.Create(path)
	defer file.Close()

	bmp.Encode(file, img)
}

type Block struct {
	X0 int
	X1 int
	Y0 int
	Y1 int
}

func SplitImageIntoBlocks(img image.Image, data []byte) ([]Block, error) {
	bounds := img.Bounds()
	imgW := bounds.Max.X - bounds.Min.X
	imgH := bounds.Max.Y - bounds.Min.Y

	if imgW == 0 || imgH == 0 {
		return nil, fmt.Errorf("контейнер имеет нулевые размеры")
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("ЦВЗ пуст")
	}

	totalBits := len(data) * 8

	const targetMultiplier = 4
	targetBlocks := totalBits * targetMultiplier

	totalPixels := imgW * imgH

	if targetBlocks > totalPixels {
		return nil, fmt.Errorf(
			"изображение слишком мало: %d пикселей, нужно не менее %d для %d бит данных",
			totalPixels, targetBlocks, totalBits,
		)
	}

	cols, rows := optimalGrid(imgW, imgH, targetBlocks)

	baseW := imgW / cols
	baseH := imgH / rows
	remW := imgW % cols
	remH := imgH % rows

	blocks := make([]Block, 0, cols*rows)

	y := bounds.Min.Y
	for row := range rows {
		h := baseH
		if row < remH {
			h++
		}

		x := bounds.Min.X
		for col := range cols {
			w := baseW
			if col < remW {
				w++
			}

			blocks = append(blocks, Block{
				X0: x,
				X1: x + w,
				Y0: y,
				Y1: y + h,
			})
			x += w
		}
		y += h
	}

	return blocks, nil
}

func optimalGrid(imgW, imgH, minBlocks int) (cols, rows int) {
	bestCols, bestRows := 1, minBlocks
	bestAspectDiff := math.MaxFloat64

	for c := 1; c <= imgW; c++ {
		r := (minBlocks + c - 1) / c
		if r > imgH {
			continue
		}

		blockW := float64(imgW) / float64(c)
		blockH := float64(imgH) / float64(r)

		aspect := blockW / blockH
		if aspect < 1 {
			aspect = 1 / aspect
		}
		diff := aspect - 1.0

		if diff < bestAspectDiff {
			bestAspectDiff = diff
			bestCols = c
			bestRows = r
		}
	}

	return bestCols, bestRows
}

func validateBlock(img image.Image, b Block) error {
	bounds := img.Bounds()

	if b.X0 < 0 || b.Y0 < 0 || b.X1 > bounds.Max.X || b.Y1 > bounds.Max.Y {
		return fmt.Errorf("блок выходит за пределы изображения: блок=(%d,%d,%d,%d), размер=(%d,%d)",
			b.X0, b.Y0, b.X1, b.Y1, bounds.Max.X, bounds.Max.Y)
	}
	if b.X0 >= b.X1 || b.Y0 >= b.Y1 {
		return fmt.Errorf("некорректные границы блока: X0=%d >= X1=%d или Y0=%d >= Y1=%d",
			b.X0, b.X1, b.Y0, b.Y1)
	}

	return nil
}

func MeanBlueInBlock(img *image.RGBA, b Block) (float64, error) {
	if err := validateBlock(img, b); err != nil {
		return 0, err
	}

	var sumBlue uint64
	minX := img.Rect.Min.X
	minY := img.Rect.Min.Y

	for y := b.Y0; y < b.Y1; y++ {
		rowOff := (y - minY) * img.Stride
		for x := b.X0; x < b.X1; x++ {
			off := rowOff + (x-minX)*4
			sumBlue += uint64(img.Pix[off+2])
		}
	}

	pixelCount := uint64((b.X1 - b.X0) * (b.Y1 - b.Y0))
	return float64(sumBlue) / float64(pixelCount), nil
}

func BlockLocalStdDev(img *image.RGBA, block Block) (float64, error) {
	if err := validateBlock(img, block); err != nil {
		return 0, err
	}

	var sumL, sumL2 float64
	var n float64
	minX := img.Rect.Min.X
	minY := img.Rect.Min.Y

	for y := block.Y0; y < block.Y1; y++ {
		rowOff := (y - minY) * img.Stride
		for x := block.X0; x < block.X1; x++ {
			off := rowOff + (x-minX)*4
			// ITU-R BT.601
			lum := 0.299*float64(img.Pix[off]) + 0.587*float64(img.Pix[off+1]) + 0.114*float64(img.Pix[off+2])
			sumL += lum
			sumL2 += lum * lum
			n++
		}
	}

	if n == 0 {
		return 0, fmt.Errorf("блок не содержит пикселей")
	}

	mean := sumL / n

	var variance float64
	if n > 1 {
		variance = (sumL2 - n*mean*mean) / (n - 1)
	}
	if variance < 0 {
		variance = 0
	}

	return math.Sqrt(variance), nil
}

func BlockEdgeProximity(img image.Image, b Block) float64 {
	bounds := img.Bounds()
	imgW := bounds.Max.X - bounds.Min.X
	imgH := bounds.Max.Y - bounds.Min.Y

	if imgW == 0 || imgH == 0 {
		return 0.0
	}

	cx := float64(bounds.Min.X) + float64(imgW)/2.0
	cy := float64(bounds.Min.Y) + float64(imgH)/2.0

	bx := float64(b.X0+b.X1) / 2.0
	by := float64(b.Y0+b.Y1) / 2.0

	dx := bx - cx
	dy := by - cy
	dist := math.Sqrt(dx*dx + dy*dy)

	maxDist := math.Sqrt(
		(float64(imgW)/2.0)*(float64(imgW)/2.0) +
			(float64(imgH)/2.0)*(float64(imgH)/2.0),
	)

	if maxDist == 0 {
		return 0.0
	}

	proximity := dist / maxDist

	if proximity > 1.0 {
		proximity = 1.0
	}

	return proximity
}

func SortBlocks(img *image.RGBA, blocks []Block) {
	blueW := 0.1
	lumW := 0.4
	proxW := 0.5

	prioritites := make(map[Block]float64)

	for _, block := range blocks {
		blue, err := MeanBlueInBlock(img, block)
		if err != nil {
			prioritites[block] = 0
			continue
		}
		lum, err := BlockLocalStdDev(img, block)
		if err != nil {
			prioritites[block] = 0
			continue
		}
		prox := BlockEdgeProximity(img, block)
		prioritites[block] = blueW*blue + lumW*lum + proxW*prox
	}

	slices.SortStableFunc(blocks, func(a, b Block) int {
		return cmp.Compare(prioritites[b], prioritites[a])
	})
}

func countLSBInBlock(img *image.RGBA, block Block) uint8 {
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

func getBitAtIndex(index int, bytes []byte) (uint8, bool) {
	byteIndex := index / 8

	if byteIndex >= len(bytes) {
		return 0, false
	}

	bitIndex := uint8(7 - index%8)
	return (bytes[byteIndex] >> bitIndex) & 1, true
}

func WriteDWMToContainer(img *image.RGBA, dwm []byte, blocks []Block) (*image.RGBA, []Block, error) {
	var endIdx int

	for i, block := range blocks {
		lsb := countLSBInBlock(img, block)
		dwmBit, ok := getBitAtIndex(i, dwm)
		if !ok {
			endIdx = i
			break
		}
		if dwmBit != lsb {
			if err := FlipLSB(img, block.X0, block.Y0); err != nil {
				panic(err)
			}
		}
	}

	return img, blocks[:endIdx], nil
}

func ReadDWMFromContainer(img *image.RGBA, blocks []Block) ([]byte, error) {
	byteLen := (len(blocks) + 7) / 8
	result := make([]byte, byteLen)

	for byteI := range result {
		var resultByte byte = 0
		for bitI := range 8 {
			block := blocks[byteI*8+bitI]
			lsb := countLSBInBlock(img, block)
			resultByte += lsb << uint8(7-bitI)
		}
		result[byteI] = resultByte
	}

	return result, nil
}
