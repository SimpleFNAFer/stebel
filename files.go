package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"os"

	"golang.org/x/image/bmp"
)

func ReadDWM(path string) []byte {
	file, _ := os.ReadFile(path)
	return file
}

func SaveImg(img image.Image, path string) {
	file, _ := os.Create(path)
	defer file.Close()

	bmp.Encode(file, img)
}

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
