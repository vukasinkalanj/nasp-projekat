package engine

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/memtable"
	"github.com/vukasinkalanj/nasp-projekat/internal/sstable"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

// Engine povezuje WAL, Memtable i SSTable-ove u kompletan sistem. Get
// prvo gleda Memtable, pa SSTable-ove od najnovije ka najstarijoj.
type Engine struct {
	bm               *blockmanager.BlockManager
	wal              *wal.WAL
	mem              *memtable.Memtable
	sstableDir       string
	sstables         []*sstable.SSTable
	nextSSTableIndex int
	limitType        memtable.LimitType
	limit            int
}

// Open otvara WAL i postojeće SSTable-ove iz prošlih pokretanja, obnavlja
// Memtable iz WAL-a, i vraća spreman Engine.
func Open(walDirectory, sstableDirectory string, bm *blockmanager.BlockManager, maxRecordsPerSegment int, limitType memtable.LimitType, limit int) (*Engine, error) {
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

	existingDirs, err := filepath.Glob(filepath.Join(sstableDirectory, "sstable_*"))
	if err != nil {
		return nil, err
	}
	sort.Strings(existingDirs)

	sstables := make([]*sstable.SSTable, 0, len(existingDirs))
	for _, dir := range existingDirs {
		sst, err := sstable.Open(bm, dir)
		if err != nil {
			return nil, err
		}
		sstables = append(sstables, sst)
	}

	e := &Engine{
		bm:               bm,
		wal:              log,
		mem:              mem,
		sstableDir:       sstableDirectory,
		sstables:         sstables,
		nextSSTableIndex: len(existingDirs),
		limitType:        limitType,
		limit:            limit,
	}

	// WAL replay može ostaviti Memtable preko limita (npr. ako je sistem
	// pao tačno posle punjenja a pre flush-a) — proveravamo odmah.
	if err := e.maybeFlush(); err != nil {
		return nil, err
	}

	return e, nil
}

// Put upisuje ključ i vrednost — prvo u WAL, pa u Memtable — i flush-uje
// u SSTable ako je Memtable posle ovoga pun.
func (e *Engine) Put(key, value []byte) error {
	if err := e.wal.Append(wal.NewPutRecord(key, value)); err != nil {
		return err
	}
	e.mem.Put(key, value)
	return e.maybeFlush()
}

// Delete logički briše ključ — prvo u WAL, pa u Memtable — i flush-uje
// u SSTable ako je Memtable posle ovoga pun.
func (e *Engine) Delete(key []byte) error {
	if err := e.wal.Append(wal.NewDeleteRecord(key)); err != nil {
		return err
	}
	e.mem.Delete(key)
	return e.maybeFlush()
}

// Get vraća vrednost za ključ — prvo iz Memtable-a, pa iz SSTable-ova od
// najnovije ka najstarijoj. Staje na prvi pogodak, uključujući tombstone
// (ako je najnovija verzija obrisana, starije verzije se ne gledaju).
func (e *Engine) Get(key []byte) (value []byte, tombstone bool, found bool, err error) {
	if v, ts, ok := e.mem.Get(key); ok {
		return v, ts, true, nil
	}

	for i := len(e.sstables) - 1; i >= 0; i-- {
		v, ts, ok, err := sstable.Get(e.bm, e.sstables[i], key)
		if err != nil {
			return nil, false, false, err
		}
		if ok {
			return v, ts, true, nil
		}
	}

	return nil, false, false, nil
}

// maybeFlush flush-uje trenutni Memtable u novu SSTable ako je pun, i
// zamenjuje ga praznim. WAL segmenti se namerno NE brišu ovde — spec
// samo zabranjuje brisanje PRE flush-a, ne zahteva brisanje odmah posle
// — svesno pojednostavljenje, isto kao ranije kod otvaranja WAL-a.
func (e *Engine) maybeFlush() error {
	if !e.mem.IsFull() {
		return nil
	}

	dir := filepath.Join(e.sstableDir, fmt.Sprintf("sstable_%010d", e.nextSSTableIndex))
	sst, err := sstable.Flush(e.bm, dir, e.mem)
	if err != nil {
		return err
	}

	e.sstables = append(e.sstables, sst)
	e.nextSSTableIndex++
	e.mem = memtable.New(e.limitType, e.limit)

	return nil
}
