package config

import (
	"encoding/json"
	"os"

	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
)

// Config sadrži sva podešavanja sistema. Polja koja fajl ne sadrži
// zadržavaju podrazumevane vrednosti iz defaults().
type Config struct {
	BlockSize               int    `json:"block_size"`
	BlockCacheCapacity      int    `json:"block_cache_capacity"`
	WALMaxRecordsPerSegment int    `json:"wal_max_records_per_segment"`
	MemtableLimitType       string `json:"memtable_limit_type"` // "count" ili "memory_kb"
	MemtableLimit           int    `json:"memtable_limit"`
}

func defaults() Config {
	return Config{
		BlockSize:               4096,
		BlockCacheCapacity:      100,
		WALMaxRecordsPerSegment: 1000,
		MemtableLimitType:       "count",
		MemtableLimit:           1000,
	}
}

// Load učitava konfiguraciju sa zadate putanje. Ako fajl ne postoji,
// vraća podrazumevane vrednosti bez greške — po specifikaciji je
// konfiguracija opciona, sistem mora da radi i bez nje.
func Load(path string) (Config, error) {
	cfg := defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}

// MemtableLimitTypeValue pretvara tekstualnu vrednost iz konfiguracije
// u memtable.LimitType koji Engine očekuje.
func (c Config) MemtableLimitTypeValue() memtable.LimitType {
	if c.MemtableLimitType == "memory_kb" {
		return memtable.LimitByMemoryKB
	}
	return memtable.LimitByCount
}
