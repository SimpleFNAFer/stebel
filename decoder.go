package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"os"
)

// LoadBlocks читает массив блоков из бинарного файла.
func LoadBlocks(filename string) ([]Block, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл: %w", err)
	}
	defer f.Close()

	// Читаем количество блоков
	var count uint32
	if err := binary.Read(f, binary.BigEndian, &count); err != nil {
		return nil, fmt.Errorf("ошибка чтения количества блоков: %w", err)
	}

	// Читаем блоки
	blocks := make([]Block, count)
	for i := range blocks {
		var coords [4]int32
		if err := binary.Read(f, binary.BigEndian, &coords); err != nil {
			return nil, fmt.Errorf("ошибка чтения блока %d: %w", i, err)
		}
		blocks[i] = Block{
			X0: int(coords[0]),
			X1: int(coords[1]),
			Y0: int(coords[2]),
			Y1: int(coords[3]),
		}
	}

	return blocks, nil
}

func ReadDWMFromContainer(img *image.RGBA, blocks []Block) ([]byte, error) {
	byteLen := (len(blocks) + 7) / 8
	result := make([]byte, byteLen)

	for byteI := range result {
		var resultByte byte = 0
		for bitI := range 8 {
			block := blocks[byteI*8+bitI]
			lsb := block.CountLSB(img)
			resultByte += lsb << uint8(7-bitI)
		}
		result[byteI] = resultByte
	}

	return result, nil
}
