package main

import (
	"bytes"
	"fmt"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
)

func main() {
	bm := blockmanager.New(4096, 100) // 4KB blokovi, keš do 100 blokova

	err := bm.WriteBlock("test.db", 0, []byte("Zdravo iz bloka 0!"))
	if err != nil {
		fmt.Println("Greška pri pisanju:", err)
		return
	}

	data, err := bm.ReadBlock("test.db", 0)
	if err != nil {
		fmt.Println("Greška pri čitanju:", err)
		return
	}

	trimmed := bytes.TrimRight(data, "\x00")
	fmt.Printf("Pročitano (%d od %d bajtova): %s\n", len(trimmed), len(data), trimmed)
}
