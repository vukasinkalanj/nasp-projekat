package wal

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"time"
)

// Record predstavlja jedan zapis u WAL-u — bilo PUT ili DELETE operaciju.
type Record struct {
	Timestamp int64
	Tombstone bool
	Key       []byte
	Value     []byte
}

const (
	crcSize       = 4
	timestampSize = 8
	tombstoneSize = 1
	keySizeSize   = 8
	valueSizeSize = 8

	bodyHeaderSize   = timestampSize + tombstoneSize + keySizeSize + valueSizeSize // 25
	recordHeaderSize = crcSize + bodyHeaderSize                                    // 29
)

// NewPutRecord pravi zapis za PUT operaciju.
func NewPutRecord(key, value []byte) Record {
	return Record{Timestamp: time.Now().UnixNano(), Tombstone: false, Key: key, Value: value}
}

// NewDeleteRecord pravi zapis za logičko brisanje (tombstone).
func NewDeleteRecord(key []byte) Record {
	return Record{Timestamp: time.Now().UnixNano(), Tombstone: true, Key: key}
}

// Encode pretvara Record u niz bajtova spreman za upis na disk.
func (r Record) Encode() []byte {
	body := make([]byte, bodyHeaderSize+len(r.Key)+len(r.Value))

	binary.BigEndian.PutUint64(body[0:8], uint64(r.Timestamp))
	if r.Tombstone {
		body[8] = 1
	}
	binary.BigEndian.PutUint64(body[9:17], uint64(len(r.Key)))
	binary.BigEndian.PutUint64(body[17:25], uint64(len(r.Value)))
	copy(body[25:25+len(r.Key)], r.Key)
	copy(body[25+len(r.Key):], r.Value)

	crc := crc32.ChecksumIEEE(body)

	record := make([]byte, crcSize+len(body))
	binary.BigEndian.PutUint32(record[0:4], crc)
	copy(record[4:], body)

	return record
}

// Decode čita jedan Record iz niza bajtova i proverava CRC. Vraća i broj
// bajtova koje je zapis zauzeo — bitno kasnije kad čitamo više zapisa
// jedan za drugim iz istog segmenta.
func Decode(data []byte) (Record, int, error) {
	if len(data) < recordHeaderSize {
		return Record{}, 0, errors.New("nedovoljno podataka za header zapisa")
	}

	expectedCRC := binary.BigEndian.Uint32(data[0:4])
	body := data[4:]

	timestamp := int64(binary.BigEndian.Uint64(body[0:8]))
	tombstone := body[8] == 1
	keySize := binary.BigEndian.Uint64(body[9:17])
	valueSize := binary.BigEndian.Uint64(body[17:25])

	totalSize := recordHeaderSize + int(keySize) + int(valueSize)
	if len(data) < totalSize {
		return Record{}, 0, errors.New("nedovoljno podataka za ceo zapis")
	}

	if crc32.ChecksumIEEE(data[4:totalSize]) != expectedCRC {
		return Record{}, 0, errors.New("CRC provera nije prošla — zapis je oštećen")
	}

	key := make([]byte, keySize)
	copy(key, body[25:25+keySize])
	value := make([]byte, valueSize)
	copy(value, body[25+keySize:25+keySize+valueSize])

	return Record{Timestamp: timestamp, Tombstone: tombstone, Key: key, Value: value}, totalSize, nil
}

// PeekSizes čita samo KeySize i ValueSize direktno iz zaglavlja zapisa
// (recordHeaderSize bajtova, sa CRC-om na početku) — korisno kad smo
// pročitali samo header i treba da znamo koliko još bajtova čitati.
func PeekSizes(header []byte) (keySize, valueSize uint64) {
	body := header[4:]
	keySize = binary.BigEndian.Uint64(body[9:17])
	valueSize = binary.BigEndian.Uint64(body[17:25])
	return
}

// RecordHeaderSize je broj bajtova zaglavlja zapisa (CRC + Timestamp +
// Tombstone + KeySize + ValueSize) — koliko treba pročitati pre nego što
// znamo dužinu ključa i vrednosti.
const RecordHeaderSize = recordHeaderSize
