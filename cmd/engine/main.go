package main

import (
	"fmt"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/engine"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
)

func main() {
	bm := blockmanager.New(4096, 100)

	eng, err := engine.Open("data/wal", bm, 1000, memtable.LimitByCount, 1000)
	if err != nil {
		fmt.Println("Greška pri otvaranju:", err)
		return
	}

	value, _, found := eng.Get([]byte("ime"))
	if found {
		fmt.Printf("Podatak već postoji iz prošlog pokretanja: ime = %s\n", value)
	} else {
		fmt.Println("Prvi put — upisujem podatak.")
		eng.Put([]byte("ime"), []byte("Vukasin"))
	}
}
