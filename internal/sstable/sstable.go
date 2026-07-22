package sstable

import (
	"sort"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

// KeyOffset povezuje ključ sa pozicijom njegovog zapisa u Data fajlu —
// ovo je sirovina za Index koji pravimo u sledećem koraku.
type KeyOffset struct {
	Key    []byte
	Offset int64
}

// WriteData sortira zapise iz Memtable-a po ključu i upisuje ih u Data
// fajl na zadatoj putanji. Vraća poziciju svakog ključa u fajlu.
func WriteData(bm *blockmanager.BlockManager, path string, mt *memtable.Memtable) ([]KeyOffset, error) {
	entries := mt.Entries()
	sort.Slice(entries, func(i, j int) bool {
		return string(entries[i].Key) < string(entries[j].Key)
	})

	offsets := make([]KeyOffset, 0, len(entries))
	var pos int64 = 0

	for _, e := range entries {
		var record wal.Record
		if e.Tombstone {
			record = wal.NewDeleteRecord(e.Key)
		} else {
			record = wal.NewPutRecord(e.Key, e.Value)
		}

		encoded := record.Encode()
		if err := bm.WriteAt(path, pos, encoded); err != nil {
			return nil, err
		}

		offsets = append(offsets, KeyOffset{Key: e.Key, Offset: pos})
		pos += int64(len(encoded))
	}

	return offsets, nil
}
