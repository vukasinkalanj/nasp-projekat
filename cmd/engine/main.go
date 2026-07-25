package main

import (
	"fmt"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/engine"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
)

func main() {
	bm := blockmanager.New(4096, 100)

	// Namerno mali limit (2) da forsiramo vise flush-eva tokom testa.
	eng, err := engine.Open("data/wal", "data/sstable", bm, 1000, memtable.LimitByCount, 2)
	if err != nil {
		fmt.Println("Greška pri otvaranju:", err)
		return
	}

	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}

	must(eng.Put([]byte("a"), []byte("1")))
	must(eng.Put([]byte("b"), []byte("2"))) // memtable pun -> flush u sstable_0
	must(eng.Put([]byte("c"), []byte("3")))
	must(eng.Put([]byte("b"), []byte("2-izmenjeno"))) // memtable pun -> flush u sstable_1
	must(eng.Delete([]byte("a")))                     // "a" je bio u sstable_0, brisanje ide u novi memtable

	show := func(eng *engine.Engine, key string) {
		value, tombstone, found, err := eng.Get([]byte(key))
		if err != nil {
			fmt.Printf("  %s: greška: %v\n", key, err)
		} else if !found {
			fmt.Printf("  %s: nije pronađen\n", key)
		} else if tombstone {
			fmt.Printf("  %s: obrisan\n", key)
		} else {
			fmt.Printf("  %s: %s\n", key, value)
		}
	}

	fmt.Println("Pre 'restarta':")
	show(eng, "a")
	show(eng, "b")
	show(eng, "c")

	// Simuliramo restart programa: nov Engine nad istim direktorijumima.
	eng2, err := engine.Open("data/wal", "data/sstable", bm, 1000, memtable.LimitByCount, 2)
	if err != nil {
		fmt.Println("Greška pri ponovnom otvaranju:", err)
		return
	}

	fmt.Println("\nPosle 'restarta' (nov Engine, isti fajlovi na disku):")
	show(eng2, "a")
	show(eng2, "b")
	show(eng2, "c")
}
