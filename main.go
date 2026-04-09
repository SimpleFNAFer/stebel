package main

import (
	"fmt"
	"os"
)

const (
	defaultContainer = "test/container.bmp"
	defaultDWM       = "test/dwm.png"
	// defaultDWM            = "test/dwm.txt"
	contFilledOverlayPath = "test/cont_overlay.bmp"
	contFilledPath        = "test/cont_filled.bmp"
	dwmGotPath            = "test/dwm_got.png"
	// dwmGotPath = "test/dwm_got.txt"

	keyPath = "test/key.bin"
)

func main() {
	PrintBMPInfo(defaultContainer)
	PrintDWMSize(defaultDWM)

	cont := ReadBMP(defaultContainer)
	dwm := ReadDWM(defaultDWM)

	blocks, _ := Blocks(cont, dwm)
	fmt.Printf("Кол-во блоков: %d\n\n", len(blocks))

	SortBlocks(cont, blocks)

	contFilled, keyBlocks, mutated, err := WriteDWMToContainer(cont, dwm, blocks)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Контейнер заполнен, блоков изменено: %d\n", len(mutated))

	contFilledOverlay := OverlayBlocks(contFilled, keyBlocks, mutated)
	SaveImg(contFilledOverlay, contFilledOverlayPath)
	SaveImg(contFilled, contFilledPath)

	SaveBlocks(keyPath, keyBlocks)

	contFilledFS := ReadBMP(contFilledPath)
	keyFS, _ := LoadBlocks(keyPath)

	dwmGot, _ := ReadDWMFromContainer(contFilledFS, keyFS)

	os.WriteFile(dwmGotPath, dwmGot, 0644)

	CheckContainerMetrics(defaultContainer, contFilledPath)
}
