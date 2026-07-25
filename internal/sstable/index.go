package sstable

import (
	"encoding/binary"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
)

// encodeIndexEntry pretvara jedan (ključ, offset) par u bajtove:
// KeySize (8B) | Key (promenljivo) | Offset (8B).
func encodeIndexEntry(key []byte, offset int64) []byte {
	buf := make([]byte, 8+len(key)+8)
	binary.BigEndian.PutUint64(buf[0:8], uint64(len(key)))
	copy(buf[8:8+len(key)], key)
	binary.BigEndian.PutUint64(buf[8+len(key):], uint64(offset))
	return buf
}

// decodeIndexEntry čita jedan (ključ, offset) par iz bajtova, počev od
// pozicije 0 u data. Vraća i broj pročitanih bajtova.
func decodeIndexEntry(data []byte) (key []byte, offset int64, consumed int) {
	keySize := binary.BigEndian.Uint64(data[0:8])
	key = make([]byte, keySize)
	copy(key, data[8:8+keySize])
	offset = int64(binary.BigEndian.Uint64(data[8+keySize : 16+keySize]))
	consumed = int(16 + keySize)
	return
}

// WriteIndex upisuje (ključ, offset) parove u Index fajl. Vraća poziciju
// svakog zapisa UNUTAR Index fajla (treba za Summary) i ukupnu veličinu
// Index fajla u bajtovima (treba za bezbedno skeniranje pri Get-u).
func WriteIndex(bm *blockmanager.BlockManager, path string, entries []KeyOffset) (indexPositions []KeyOffset, totalSize int64, err error) {
	var pos int64 = 0
	indexPositions = make([]KeyOffset, 0, len(entries))

	for _, e := range entries {
		encoded := encodeIndexEntry(e.Key, e.Offset)
		if err := bm.WriteAt(path, pos, encoded); err != nil {
			return nil, 0, err
		}
		indexPositions = append(indexPositions, KeyOffset{Key: e.Key, Offset: pos})
		pos += int64(len(encoded))
	}

	return indexPositions, pos, nil
}

// ReadIndexEntry čita jedan (ključ, offset) par sa zadate pozicije u
// fajlu — prvo pročita veličinu ključa, pa tek onda tačno toliko
// bajtova. Koristi se i za Index i za redak popis u Summary-ju.
func ReadIndexEntry(bm *blockmanager.BlockManager, path string, pos int64) (key []byte, offset int64, consumed int, err error) {
	sizeBuf, err := bm.ReadAt(path, pos, 8)
	if err != nil {
		return nil, 0, 0, err
	}
	keySize := binary.BigEndian.Uint64(sizeBuf)

	full, err := bm.ReadAt(path, pos, 16+int64(keySize))
	if err != nil {
		return nil, 0, 0, err
	}

	key, offset, consumed = decodeIndexEntry(full)
	return key, offset, consumed, nil
}
