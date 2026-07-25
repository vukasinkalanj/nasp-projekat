package sstable

import (
	"crypto/sha256"
	"encoding/binary"
	"math"

	"github.com/vukasinkalanj/nasp-projekat/internal/blockmanager"
)

// BloomFilter je niz bitova plus nekoliko heš funkcija. Svaki dodati
// ključ upali VIŠE bitova (ne samo jedan) — to smanjuje šansu da se dva
// različita ključa slučajno poklope na svim pozicijama.
type BloomFilter struct {
	bits         []byte
	numBits      uint64
	numHashFuncs uint
}

// NewBloomFilter pravi filter dimenzionisan za expectedElements ključeva,
// uz željenu verovatnoću lažnog pozitiva falsePositiveRate (npr. 0.01 = 1%).
func NewBloomFilter(expectedElements int, falsePositiveRate float64) *BloomFilter {
	m := optimalNumBits(expectedElements, falsePositiveRate)
	k := optimalNumHashFuncs(m, expectedElements)

	return &BloomFilter{
		bits:         make([]byte, (m+7)/8),
		numBits:      m,
		numHashFuncs: k,
	}
}

func optimalNumBits(n int, p float64) uint64 {
	m := -1 * float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)
	return uint64(math.Ceil(m))
}

func optimalNumHashFuncs(m uint64, n int) uint {
	k := (float64(m) / float64(n)) * math.Ln2
	if k < 1 {
		k = 1
	}
	return uint(math.Round(k))
}

// hashes vraća numHashFuncs pozicija u bit nizu za dati ključ. sum1/sum2
// dolaze iz SHA-256 heša ključa, kombinovanih u k pozicija (Kirsch-
// Mitzenmacher double hashing).
func (bf *BloomFilter) hashes(key []byte) []uint64 {
	digest := sha256.Sum256(key)
	sum1 := binary.BigEndian.Uint64(digest[0:8])
	sum2 := binary.BigEndian.Uint64(digest[8:16])

	positions := make([]uint64, bf.numHashFuncs)
	for i := uint(0); i < bf.numHashFuncs; i++ {
		positions[i] = (sum1 + uint64(i)*sum2) % bf.numBits
	}
	return positions
}

// Add dodaje ključ u filter.
func (bf *BloomFilter) Add(key []byte) {
	for _, pos := range bf.hashes(key) {
		bf.bits[pos/8] |= 1 << (pos % 8)
	}
}

// MightContain vraća false ako je ključ SIGURNO odsutan, true ako MOŽDA
// postoji (treba proveriti dalje, u Summary/Index/Data).
func (bf *BloomFilter) MightContain(key []byte) bool {
	for _, pos := range bf.hashes(key) {
		if bf.bits[pos/8]&(1<<(pos%8)) == 0 {
			return false
		}
	}
	return true
}

// Encode pretvara filter u bajtove za upis na disk.
func (bf *BloomFilter) Encode() []byte {
	header := make([]byte, 16)
	binary.BigEndian.PutUint64(header[0:8], bf.numBits)
	binary.BigEndian.PutUint64(header[8:16], uint64(bf.numHashFuncs))
	return append(header, bf.bits...)
}

// DecodeBloomFilter čita filter iz bajtova napravljenih pomoću Encode.
func DecodeBloomFilter(data []byte) *BloomFilter {
	numBits := binary.BigEndian.Uint64(data[0:8])
	numHashFuncs := uint(binary.BigEndian.Uint64(data[8:16]))
	bits := make([]byte, len(data)-16)
	copy(bits, data[16:])

	return &BloomFilter{bits: bits, numBits: numBits, numHashFuncs: numHashFuncs}
}

// ReadBloomFilter čita filter sa diska preko Block manager-a: prvo
// zaglavlje (16B, sadrži numBits), pa tačno onoliko bajtova bit-niza
// koliko zaglavlje kaže da ima.
func ReadBloomFilter(bm *blockmanager.BlockManager, path string) (*BloomFilter, error) {
	header, err := bm.ReadAt(path, 0, 16)
	if err != nil {
		return nil, err
	}
	numBits := binary.BigEndian.Uint64(header[0:8])
	bitsLen := (numBits + 7) / 8

	full, err := bm.ReadAt(path, 0, 16+int64(bitsLen))
	if err != nil {
		return nil, err
	}
	return DecodeBloomFilter(full), nil
}
