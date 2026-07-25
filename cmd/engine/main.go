package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/config"
	"github.com/vukasinkalanj/nasp-projekat/internal/engine"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		fmt.Println("Greška pri čitanju konfiguracije:", err)
		return
	}

	bm := blockmanager.New(cfg.BlockSize, cfg.BlockCacheCapacity)

	eng, err := engine.Open(cfg, "data/wal", "data/sstable", bm)
	if err != nil {
		fmt.Println("Greška pri otvaranju:", err)
		return
	}

	fmt.Println("KV engine spreman. Komande: PUT kljuc vrednost | GET kljuc | DELETE kljuc | EXIT")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break // EOF (Ctrl+D / Ctrl+Z+Enter) - izadji kao EXIT
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, " ", 3)
		command := strings.ToUpper(parts[0])

		switch command {
		case "PUT":
			if len(parts) < 3 {
				fmt.Println("upotreba: PUT kljuc vrednost")
				continue
			}
			if err := eng.Put([]byte(parts[1]), []byte(parts[2])); err != nil {
				fmt.Println("greška:", err)
				continue
			}
			fmt.Println("OK")

		case "GET":
			if len(parts) < 2 {
				fmt.Println("upotreba: GET kljuc")
				continue
			}
			value, tombstone, found, err := eng.Get([]byte(parts[1]))
			if err != nil {
				fmt.Println("greška:", err)
			} else if !found || tombstone {
				fmt.Println("nije pronađeno")
			} else {
				fmt.Println(string(value))
			}

		case "DELETE":
			if len(parts) < 2 {
				fmt.Println("upotreba: DELETE kljuc")
				continue
			}
			if err := eng.Delete([]byte(parts[1])); err != nil {
				fmt.Println("greška:", err)
				continue
			}
			fmt.Println("OK")

		case "EXIT", "QUIT":
			fmt.Println("Ćao!")
			return

		default:
			fmt.Println("nepoznata komanda:", parts[0])
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("greška pri čitanju unosa:", err)
	}
}
