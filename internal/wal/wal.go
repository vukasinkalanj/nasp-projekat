package wal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
)

// WAL upravlja segmentiranim, append-only logom operacija.
type WAL struct {
	directory            string
	bm                   *blockmanager.BlockManager
	maxRecordsPerSegment int

	currentSegmentIndex int
	recordsInSegment    int
	writeOffset         int64
}

// New otvara WAL u zadatom direktorijumu i počinje pisanje u nov segment.
// maxRecordsPerSegment određuje posle koliko zapisa se prelazi na sledeći.
func New(directory string, bm *blockmanager.BlockManager, maxRecordsPerSegment int) (*WAL, error) {
	if err := os.MkdirAll(directory, 0755); err != nil {
		return nil, err
	}

	existing, err := filepath.Glob(filepath.Join(directory, "wal_*.log"))
	if err != nil {
		return nil, err
	}

	return &WAL{
		directory:            directory,
		bm:                   bm,
		maxRecordsPerSegment: maxRecordsPerSegment,
		currentSegmentIndex:  len(existing),
	}, nil
}

func (w *WAL) segmentPath(index int) string {
	return filepath.Join(w.directory, fmt.Sprintf("wal_%010d.log", index))
}

// Append upisuje record na kraj trenutnog segmenta i po potrebi prelazi
// na sledeći segment.
func (w *WAL) Append(record Record) error {
	encoded := record.Encode()

	if err := w.bm.WriteAt(w.segmentPath(w.currentSegmentIndex), w.writeOffset, encoded); err != nil {
		return err
	}

	w.writeOffset += int64(len(encoded))
	w.recordsInSegment++

	if w.recordsInSegment >= w.maxRecordsPerSegment {
		w.currentSegmentIndex++
		w.recordsInSegment = 0
		w.writeOffset = 0
	}

	return nil
}

// ReadAll čita sve zapise iz svih segmenata, jedan po jedan sa diska.
// Koristi se pri pokretanju sistema da se obnovi stanje Memtable-a.
func (w *WAL) ReadAll() ([]Record, error) {
	var records []Record

	for segmentIndex := 0; segmentIndex <= w.currentSegmentIndex; segmentIndex++ {
		path := w.segmentPath(segmentIndex)
		var offset int64 = 0

		for {
			header, err := w.bm.ReadAt(path, offset, recordHeaderSize)
			if err != nil {
				break
			}

			keySize, valueSize := PeekSizes(header)
			totalSize := recordHeaderSize + int(keySize) + int(valueSize)

			full, err := w.bm.ReadAt(path, offset, int64(totalSize))
			if err != nil {
				break
			}

			record, size, err := Decode(full)
			if err != nil {
				break // došli smo do kraja validnih podataka u ovom segmentu
			}

			records = append(records, record)
			offset += int64(size)
		}
	}

	return records, nil
}
