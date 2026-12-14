package bitmap

type Bitmap struct {
	bits []uint64
}

func NewBitMap(size int) *Bitmap {
	return &Bitmap{
		bits: make([]uint64, (size+63)/64),
	}
}

func (b *Bitmap) IsUsed(index int) bool {
	word := index / 64
	bit := index % 64

	return b.bits[word] & (1<<bit) != 0
}

func (b *Bitmap) MarkUsed(index int) {
	word := index / 64
	bit := index % 64

	b.bits[word] |= (1<<bit)
}

func (b *Bitmap) MarkFree(index int) {
	word := index / 64
	bit := index % 64

	b.bits[word] &^= (1<<bit)
}
