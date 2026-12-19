package bitmap

import "sync"

type Bitmap struct {
	bits []uint64
	mu   sync.RWMutex
}

func NewBitMap(size int) *Bitmap {
	return &Bitmap{
		bits: make([]uint64, (size+63)/64),
	}
}

func (b *Bitmap) IsUsed(index int) bool {
	b.mu.RLock()
	word := index / 64
	bit := index % 64

	value := b.bits[word]&(1<<bit) != 0
	b.mu.RUnlock()

	return value
}

func (b *Bitmap) MarkUsed(index int) {
	b.mu.Lock()
	word := index / 64
	bit := index % 64

	b.bits[word] |= (1 << bit)
	b.mu.Unlock()
}

func (b *Bitmap) MarkFree(index int) {
	b.mu.Lock()
	word := index / 64
	bit := index % 64

	b.bits[word] &^= (1 << bit)
	b.mu.Unlock()
}
