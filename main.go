package main

import (
	"fmt"
	"os"
)

const (
	defaultContainer = "test/container.bmp"
	// defaultDWM            = "test/dwm.png"
	defaultDWM            = "test/dwm.txt"
	gridImgPath           = "test/blocks.bmp"
	contFilledGridPath    = "test/cont_blocks.bmp"
	contFilledOverlayPath = "test/cont_overlay.bmp"
	contFilledPath        = "test/cont_filled.bmp"
	// dwmGotPath            = "test/dwm_got.png"
	dwmGotPath = "test/dwm_got.txt"

	keyPath = "test/key.bin"
)

func main() {
	PrintBMPInfo(defaultContainer)
	PrintDWMSize(defaultDWM)

	cont := ReadBMP(defaultContainer)
	dwm := ReadDWM(defaultDWM)

	blocks, _ := SplitImageIntoBlocks(cont, dwm)

	gridImg := DrawBlockGridExpanded(cont, blocks)
	SaveImg(gridImg, gridImgPath)

	SortBlocks(cont, blocks)

	fmt.Println("blocks sorted")

	contFilled, keyBlocks, err := WriteDWMToContainer(cont, dwm, blocks)
	if err != nil {
		panic(err)
	}

	fmt.Println("container filled")

	contFilledGrid := DrawBlockGridExpanded(contFilled, keyBlocks)
	contFilledOverlay := OverlayBlocks(contFilled, keyBlocks)
	SaveImg(contFilledGrid, contFilledGridPath)
	SaveImg(contFilledOverlay, contFilledOverlayPath)
	SaveImg(contFilled, contFilledPath)

	SaveBlocks(keyPath, keyBlocks)

	contFilledFS := ReadBMP(contFilledPath)
	keyFS, _ := LoadBlocks(keyPath)

	dwmGot, _ := ReadDWMFromContainer(contFilledFS, keyFS)

	os.WriteFile(dwmGotPath, dwmGot, 0644)
}
