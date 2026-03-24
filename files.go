package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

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
