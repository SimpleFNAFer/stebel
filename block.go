package main

// Block обозначает прямоугольную область изображения
// x ∈ [X0; X1)
// y ∈ [Y0; Y1)
type Block struct {
	X0 int
	X1 int
	Y0 int
	Y1 int
}

// W ширина блока в пикселях
func (block *Block) W() int {
	return block.X1 - block.X0
}

// H высота блока в пикселях
func (block *Block) H() int {
	return block.Y1 - block.Y0
}

// S площадь блока в пикселях
func (block *Block) S() int {
	return block.W() * block.H()
}

func (block *Block) Center() (float64, float64) {
	cX := float64(block.X0+block.X1) / 2.0
	cY := float64(block.Y0+block.Y1) / 2.0
	return cX, cY
}
