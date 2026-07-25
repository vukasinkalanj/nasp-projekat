package sstable

import (
	"encoding/binary"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
)

// summarySparsity određuje koliko retko Summary beleži pozicije iz
// Index-a — svaki summarySparsity-ti ključ. Za ocenu 6 je fiksno; DZ1
// (ocena 7) ovo kasnije pravi podesivim kroz konfiguraciju.
const summarySparsity = 2

// encodeBounds pravi zaglavlje Summary fajla: granice ključeva (min,
// max) plus broj retkih zapisa koji sledi. Taj broj nam treba da bismo
// znali gde zapisi prestaju — Block manager ne vraća grešku kad se čita
// iza kraja fajla (vraća nule iz readBlockOrEmpty), pa bez eksplicitnog
// brojača ne bismo imali pouzdan način da prepoznamo kraj.
func encodeBounds(minKey, maxKey []byte, entryCount int) []byte {
	buf := make([]byte, 8+len(minKey)+8+len(maxKey)+8)
	binary.BigEndian.PutUint64(buf[0:8], uint64(len(minKey)))
	copy(buf[8:8+len(minKey)], minKey)
	afterMin := 8 + len(minKey)
	binary.BigEndian.PutUint64(buf[afterMin:afterMin+8], uint64(len(maxKey)))
	copy(buf[afterMin+8:afterMin+8+len(maxKey)], maxKey)
	binary.BigEndian.PutUint64(buf[afterMin+8+len(maxKey):], uint64(entryCount))
	return buf
}

// WriteSummary pravi Summary fajl: prvo granice i broj zapisa, pa redak
// popis pozicija iz Index fajla (svaki summarySparsity-ti zapis).
func WriteSummary(bm *blockmanager.BlockManager, path string, indexPositions []KeyOffset) (headerSize int64, err error) {
	if len(indexPositions) == 0 {
		return 0, nil
	}

	minKey := indexPositions[0].Key
	maxKey := indexPositions[len(indexPositions)-1].Key

	entryCount := 0
	for i := range indexPositions {
		if i%summarySparsity == 0 {
			entryCount++
		}
	}

	bounds := encodeBounds(minKey, maxKey, entryCount)
	if err := bm.WriteAt(path, 0, bounds); err != nil {
		return 0, err
	}
	pos := int64(len(bounds))

	for i, e := range indexPositions {
		if i%summarySparsity != 0 {
			continue
		}
		entry := encodeIndexEntry(e.Key, e.Offset)
		if err := bm.WriteAt(path, pos, entry); err != nil {
			return 0, err
		}
		pos += int64(len(entry))
	}

	return int64(len(bounds)), nil
}

// ReadSummaryBounds čita granice (min/max ključ) i broj retkih zapisa sa
// početka Summary fajla. Vraća i broj bajtova koje zaglavlje zauzima —
// odatle počinje redak popis (čita se pomoću ReadIndexEntry).
func ReadSummaryBounds(bm *blockmanager.BlockManager, path string) (minKey, maxKey []byte, entryCount int, headerSize int64, err error) {
	minSizeBuf, err := bm.ReadAt(path, 0, 8)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	minKeySize := binary.BigEndian.Uint64(minSizeBuf)

	afterMin := int64(8 + minKeySize)
	maxSizeBuf, err := bm.ReadAt(path, afterMin, 8)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	maxKeySize := binary.BigEndian.Uint64(maxSizeBuf)

	totalSize := afterMin + 8 + int64(maxKeySize) + 8
	full, err := bm.ReadAt(path, 0, totalSize)
	if err != nil {
		return nil, nil, 0, 0, err
	}

	minKey = make([]byte, minKeySize)
	copy(minKey, full[8:8+minKeySize])
	afterMinKey := 8 + minKeySize
	maxKey = make([]byte, maxKeySize)
	copy(maxKey, full[afterMinKey+8:afterMinKey+8+maxKeySize])
	entryCount = int(binary.BigEndian.Uint64(full[afterMinKey+8+maxKeySize:]))

	return minKey, maxKey, entryCount, totalSize, nil
}
