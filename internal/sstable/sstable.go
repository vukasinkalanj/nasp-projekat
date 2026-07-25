package sstable

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

// KeyOffset povezuje ključ sa pozicijom njegovog zapisa u nekom fajlu.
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

// SSTable čuva putanje do sve četiri datoteke, plus veličinu Index-a.
type SSTable struct {
	DataPath    string
	FilterPath  string
	IndexPath   string
	SummaryPath string
	IndexSize   int64
}

// Flush upisuje sadržaj Memtable-a kao novu SSTable u zadatom
// direktorijumu. Redosled upisa je namerno Data -> Filter -> Index ->
// Summary: ako nešto pukne na pola, Summary (upisuje se poslednji) će
// nedostajati, pa nepotpuna SSTable neće delovati validno pri čitanju.
func Flush(bm *blockmanager.BlockManager, directory string, mt *memtable.Memtable) (*SSTable, error) {
	sst := &SSTable{
		DataPath:    filepath.Join(directory, "data.db"),
		FilterPath:  filepath.Join(directory, "filter.db"),
		IndexPath:   filepath.Join(directory, "index.db"),
		SummaryPath: filepath.Join(directory, "summary.db"),
	}

	offsets, err := WriteData(bm, sst.DataPath, mt)
	if err != nil {
		return nil, fmt.Errorf("upis Data: %w", err)
	}

	filterSize := len(offsets)
	if filterSize == 0 {
		filterSize = 1
	}
	filter := NewBloomFilter(filterSize, 0.01)
	for _, e := range offsets {
		filter.Add(e.Key)
	}
	if err := bm.WriteAt(sst.FilterPath, 0, filter.Encode()); err != nil {
		return nil, fmt.Errorf("upis Filter: %w", err)
	}

	indexPositions, indexSize, err := WriteIndex(bm, sst.IndexPath, offsets)
	if err != nil {
		return nil, fmt.Errorf("upis Index: %w", err)
	}
	sst.IndexSize = indexSize

	if _, err := WriteSummary(bm, sst.SummaryPath, indexPositions); err != nil {
		return nil, fmt.Errorf("upis Summary: %w", err)
	}

	return sst, nil
}

// Open povezuje se na postojeću SSTable u direktorijumu — napravljenu
// ranijim Flush pozivom, možda i u prošlom pokretanju programa.
func Open(bm *blockmanager.BlockManager, directory string) (*SSTable, error) {
	sst := &SSTable{
		DataPath:    filepath.Join(directory, "data.db"),
		FilterPath:  filepath.Join(directory, "filter.db"),
		IndexPath:   filepath.Join(directory, "index.db"),
		SummaryPath: filepath.Join(directory, "summary.db"),
	}

	size, err := bm.FileSize(sst.IndexPath)
	if err != nil {
		return nil, err
	}
	sst.IndexSize = size

	return sst, nil
}
