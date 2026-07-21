package blockmanager

import (
	"errors"
	"fmt"
	"os"
)

// BlockManager čita i piše fiksne blokove podataka u fajlovima na disku,
// uz LRU keš da izbegne nepotrebna čitanja sa diska.
type BlockManager struct {
	blockSize int
	cache     *lruCache
}

// New pravi novi BlockManager. blockSize je veličina bloka u bajtovima,
// cacheCapacity je koliko blokova keš sme da drži u memoriji.
func New(blockSize int, cacheCapacity int) *BlockManager {
	return &BlockManager{
		blockSize: blockSize,
		cache:     newLRUCache(cacheCapacity),
	}
}

func cacheKey(path string, blockIndex int64) string {
	return fmt.Sprintf("%s:%d", path, blockIndex)
}

// WriteBlock upisuje content na poziciju blockIndex u fajlu path.
func (bm *BlockManager) WriteBlock(path string, blockIndex int64, content []byte) error {
	if len(content) > bm.blockSize {
		return errors.New("sadržaj je veći od veličine bloka")
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	block := make([]byte, bm.blockSize)
	copy(block, content)

	offset := blockIndex * int64(bm.blockSize)
	if _, err := file.WriteAt(block, offset); err != nil {
		return err
	}

	key := cacheKey(path, blockIndex)
	if _, ok := bm.cache.get(key); ok {
		bm.cache.put(key, block)
	}

	return nil
}

// ReadBlock čita blok na poziciji blockIndex iz fajla path — prvo iz keša,
// a tek ako ga tamo nema, sa diska.
func (bm *BlockManager) ReadBlock(path string, blockIndex int64) ([]byte, error) {
	key := cacheKey(path, blockIndex)

	if cached, ok := bm.cache.get(key); ok {
		return cached, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	block := make([]byte, bm.blockSize)
	offset := blockIndex * int64(bm.blockSize)
	if _, err := file.ReadAt(block, offset); err != nil {
		return nil, err
	}

	bm.cache.put(key, block)
	return block, nil
}
