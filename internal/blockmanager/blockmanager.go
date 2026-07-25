package blockmanager

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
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

// readBlockOrEmpty čita blok, ali ako fajl ili taj blok još ne postoje na
// disku, vraća prazan (nulama popunjen) blok umesto greške.
func (bm *BlockManager) readBlockOrEmpty(path string, blockIndex int64) ([]byte, error) {
	block, err := bm.ReadBlock(path, blockIndex)
	if err != nil {
		if os.IsNotExist(err) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return make([]byte, bm.blockSize), nil
		}
		return nil, err
	}
	return block, nil
}

// WriteAt upisuje data počev od bajt-pozicije offset u fajlu path, bez
// obzira na granice blokova — deli upis kroz onoliko blokova koliko treba.
func (bm *BlockManager) WriteAt(path string, offset int64, data []byte) error {
	remaining := data
	pos := offset

	for len(remaining) > 0 {
		blockIndex := pos / int64(bm.blockSize)
		offsetInBlock := pos % int64(bm.blockSize)

		block, err := bm.readBlockOrEmpty(path, blockIndex)
		if err != nil {
			return err
		}

		n := copy(block[offsetInBlock:], remaining)

		if err := bm.WriteBlock(path, blockIndex, block); err != nil {
			return err
		}

		remaining = remaining[n:]
		pos += int64(n)
	}

	return nil
}

// ReadAt čita length bajtova počev od bajt-pozicije offset u fajlu path,
// bez obzira na granice blokova.
func (bm *BlockManager) ReadAt(path string, offset int64, length int64) ([]byte, error) {
	result := make([]byte, 0, length)
	pos := offset

	for int64(len(result)) < length {
		blockIndex := pos / int64(bm.blockSize)
		offsetInBlock := pos % int64(bm.blockSize)

		block, err := bm.readBlockOrEmpty(path, blockIndex)
		if err != nil {
			return nil, err
		}

		available := int64(bm.blockSize) - offsetInBlock
		needed := length - int64(len(result))
		toCopy := available
		if needed < toCopy {
			toCopy = needed
		}

		result = append(result, block[offsetInBlock:offsetInBlock+toCopy]...)
		pos += toCopy
	}

	return result, nil
}

// FileSize vraća veličinu fajla u bajtovima, ili 0 ako fajl ne postoji.
// Ide preko os.Stat (samo metapodaci, ne sadržaj fajla) — čitanje/pisanje
// sadržaja i dalje isključivo ide preko WriteBlock/ReadBlock iznad.
func (bm *BlockManager) FileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	return info.Size(), nil
}
