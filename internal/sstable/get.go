package sstable

import (
	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
	"github.com/vukasinkalanj/nasp-projekat/internal/wal"
)

// Get traži ključ u jednoj SSTable, redom: Filter, Summary, Index, Data.
// found=false znači da ključa nema u ovoj SSTable.
func Get(bm *blockmanager.BlockManager, sst *SSTable, key []byte) (value []byte, tombstone bool, found bool, err error) {
	filter, err := ReadBloomFilter(bm, sst.FilterPath)
	if err != nil {
		return nil, false, false, err
	}
	if !filter.MightContain(key) {
		return nil, false, false, nil
	}

	minKey, maxKey, entryCount, headerSize, err := ReadSummaryBounds(bm, sst.SummaryPath)
	if err != nil {
		return nil, false, false, err
	}
	if string(key) < string(minKey) || string(key) > string(maxKey) {
		return nil, false, false, nil
	}

	startOffset, err := findStartInSummary(bm, sst.SummaryPath, headerSize, entryCount, key)
	if err != nil {
		return nil, false, false, err
	}

	dataOffset, found, err := scanIndex(bm, sst.IndexPath, startOffset, sst.IndexSize, key)
	if err != nil || !found {
		return nil, false, false, err
	}

	return readDataRecord(bm, sst.DataPath, dataOffset)
}

// findStartInSummary prolazi kroz redak popis u Summary-ju i vraća
// poziciju u Index fajlu poslednjeg summary zapisa čiji je ključ <=
// traženi — odatle Index sigurno sadrži traženi ključ, ako ga ima.
func findStartInSummary(bm *blockmanager.BlockManager, summaryPath string, headerSize int64, entryCount int, key []byte) (int64, error) {
	var startIndexOffset int64 = 0
	pos := headerSize

	for i := 0; i < entryCount; i++ {
		entryKey, indexOffset, consumed, err := ReadIndexEntry(bm, summaryPath, pos)
		if err != nil {
			return 0, err
		}
		if string(entryKey) > string(key) {
			break
		}
		startIndexOffset = indexOffset
		pos += int64(consumed)
	}

	return startIndexOffset, nil
}

// scanIndex čita Index fajl od startOffset do najviše endOffset (stvarna
// veličina Index fajla — bez ove granice bismo posle pravog sadržaja
// nastavili da čitamo nule i nikad ne stali). Pošto je Index sortiran,
// prestajemo i čim naiđemo na ključ veći od traženog.
func scanIndex(bm *blockmanager.BlockManager, indexPath string, startOffset, endOffset int64, key []byte) (dataOffset int64, found bool, err error) {
	pos := startOffset

	for pos < endOffset {
		entryKey, offset, consumed, err := ReadIndexEntry(bm, indexPath, pos)
		if err != nil {
			return 0, false, err
		}
		if string(entryKey) == string(key) {
			return offset, true, nil
		}
		if string(entryKey) > string(key) {
			return 0, false, nil
		}
		pos += int64(consumed)
	}

	return 0, false, nil
}

// readDataRecord čita i dekodira jedan zapis iz Data fajla na zadatoj
// poziciji — isti dvostepeni obrazac (header pa tačna veličina) kao
// svuda drugde u projektu.
func readDataRecord(bm *blockmanager.BlockManager, dataPath string, offset int64) ([]byte, bool, bool, error) {
	header, err := bm.ReadAt(dataPath, offset, wal.RecordHeaderSize)
	if err != nil {
		return nil, false, false, err
	}
	keySize, valueSize := wal.PeekSizes(header)
	totalSize := wal.RecordHeaderSize + int(keySize) + int(valueSize)

	full, err := bm.ReadAt(dataPath, offset, int64(totalSize))
	if err != nil {
		return nil, false, false, err
	}

	record, _, err := wal.Decode(full)
	if err != nil {
		return nil, false, false, err
	}

	return record.Value, record.Tombstone, true, nil
}
