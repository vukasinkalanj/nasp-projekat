package main

import (
	"fmt"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

func main() {
	bm := blockmanager.New(4096, 100)

	log, err := wal.New("data/wal", bm, 2) // namerno mali segment (2 zapisa) da vidimo prelazak na sledeci
	if err != nil {
		fmt.Println("Greška pri otvaranju WAL-a:", err)
		return
	}

	entries := []wal.Record{
		wal.NewPutRecord([]byte("ime"), []byte("Vukasin")),
		wal.NewPutRecord([]byte("grad"), []byte("Beograd")),
		wal.NewPutRecord([]byte("fakultet"), []byte("FTN")),
		wal.NewDeleteRecord([]byte("grad")),
	}

	for _, record := range entries {
		if err := log.Append(record); err != nil {
			fmt.Println("Greška pri upisu:", err)
			return
		}
	}

	records, err := log.ReadAll()
	if err != nil {
		fmt.Println("Greška pri čitanju:", err)
		return
	}

	fmt.Printf("Pronađeno %d zapisa:\n", len(records))
	for _, r := range records {
		if r.Tombstone {
			fmt.Printf("  DELETE %s\n", r.Key)
		} else {
			fmt.Printf("  PUT %s = %s\n", r.Key, r.Value)
		}
	}
}
