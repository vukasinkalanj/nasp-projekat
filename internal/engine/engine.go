package engine

import (
	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

// Engine povezuje WAL i Memtable — sve promene prvo idu u WAL, pa tek
// onda u Memtable, radi oporavka posle pada sistema.
type Engine struct {
	wal *wal.WAL
	mem *memtable.Memtable
}

// Open otvara WAL na disku, obnavlja Memtable iz njegovog sadržaja
// (replay), i vraća spreman Engine.
func Open(walDirectory string, bm *blockmanager.BlockManager, maxRecordsPerSegment int, limitType memtable.LimitType, limit int) (*Engine, error) {
	log, err := wal.New(walDirectory, bm, maxRecordsPerSegment)
	if err != nil {
		return nil, err
	}

	mem := memtable.New(limitType, limit)

	records, err := log.ReadAll()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		if record.Tombstone {
			mem.Delete(record.Key)
		} else {
			mem.Put(record.Key, record.Value)
		}
	}

	return &Engine{wal: log, mem: mem}, nil
}

// Put upisuje ključ i vrednost — prvo u WAL, pa u Memtable.
func (e *Engine) Put(key, value []byte) error {
	if err := e.wal.Append(wal.NewPutRecord(key, value)); err != nil {
		return err
	}
	e.mem.Put(key, value)
	return nil
}

// Delete logički briše ključ — prvo u WAL, pa u Memtable.
func (e *Engine) Delete(key []byte) error {
	if err := e.wal.Append(wal.NewDeleteRecord(key)); err != nil {
		return err
	}
	e.mem.Delete(key)
	return nil
}

// Get vraća vrednost za ključ (za sada samo iz Memtable-a — SSTable
// dolazi kasnije).
func (e *Engine) Get(key []byte) (value []byte, tombstone bool, found bool) {
	return e.mem.Get(key)
}
