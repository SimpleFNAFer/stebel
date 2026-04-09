package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"math/rand"
	"os"
)

func WriteDWMToContainer(
	img *image.RGBA,
	dwm []byte,
	blocks []Block,
) (*image.RGBA, []Block, map[int]struct{}, error) {
	mutated := make(map[int]struct{})
	var endIdx int

	for i, block := range blocks {
		lsb := block.CountLSB(img)
		dwmBit, ok := getBitAtIndex(i, dwm)
		if !ok {
			endIdx = i
			break
		}
		if dwmBit != lsb {
			randomX := rand.Intn(block.X1-block.X0) + block.X0
			randomY := rand.Intn(block.Y1-block.Y0) + block.Y0

			if err := FlipLSB(img, randomX, randomY); err != nil {
				panic(err)
			}
			mutated[i] = struct{}{}
		}
	}

	return img, blocks[:endIdx], mutated, nil
}

func SaveBlocks(filename string, blocks []Block) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("не удалось создать файл: %w", err)
	}
	defer f.Close()

	// Записываем количество блоков
	count := uint32(len(blocks))
	if err := binary.Write(f, binary.BigEndian, count); err != nil {
		return fmt.Errorf("ошибка записи количества блоков: %w", err)
	}

	// Записываем каждый блок
	for _, b := range blocks {
		coords := [4]int32{int32(b.X0), int32(b.X1), int32(b.Y0), int32(b.Y1)}
		if err := binary.Write(f, binary.BigEndian, coords); err != nil {
			return fmt.Errorf("ошибка записи блока: %w", err)
		}
	}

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
