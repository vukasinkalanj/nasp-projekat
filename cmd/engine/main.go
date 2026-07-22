package main

import (
	"fmt"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
	"github.com/vukasinkalanj/nasp-projekat/internal/sstable"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

func main() {
	bm := blockmanager.New(4096, 100)

	mt := memtable.New(memtable.LimitByCount, 100)
	mt.Put([]byte("pear"), []byte("voce"))
	mt.Put([]byte("apple"), []byte("jabuka"))
	mt.Put([]byte("cherry"), []byte("tresnja"))
	mt.Delete([]byte("banana"))

	path := "data/sstable/data.db"
	offsets, err := sstable.WriteData(bm, path, mt)
	if err != nil {
		fmt.Println("Greška pri pisanju:", err)
		return
	}

	fmt.Println("Zapisano po abecednom redosledu:")
	for _, ko := range offsets {
		fmt.Printf("  %s (offset %d)\n", ko.Key, ko.Offset)
	}

	fmt.Println("\nČitanje nazad (isti obrazac kao kod WAL-a):")
	var pos int64 = 0
	for range offsets {
		header, err := bm.ReadAt(path, pos, wal.RecordHeaderSize)
		if err != nil {
			fmt.Println("Greška pri čitanju:", err)
			return
		}
		keySize, valueSize := wal.PeekSizes(header)
		totalSize := wal.RecordHeaderSize + int(keySize) + int(valueSize)

		full, err := bm.ReadAt(path, pos, int64(totalSize))
		if err != nil {
			fmt.Println("Greška pri čitanju:", err)
			return
		}

		record, size, err := wal.Decode(full)
		if err != nil {
			fmt.Println("Greška pri dekodiranju:", err)
			return
		}

		if record.Tombstone {
			fmt.Printf("  DELETE %s\n", record.Key)
		} else {
			fmt.Printf("  PUT %s = %s\n", record.Key, record.Value)
		}
		pos += int64(size)
	}
}
