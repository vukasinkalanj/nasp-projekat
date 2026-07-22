package memtable

// entry čuva vrednost i da li je ključ logički obrisan (tombstone).
type entry struct {
	value     []byte
	tombstone bool
}

// LimitType određuje na osnovu čega se meri da li je Memtable pun.
type LimitType int

const (
	LimitByCount LimitType = iota
	LimitByMemoryKB
)

// Memtable je struktura u memoriji koja privremeno drži najsvežije
// izmene pre nego što se flush-uju u SSTable.
type Memtable struct {
	data      map[string]entry
	limitType LimitType
	limit     int // broj elemenata ILI KB, zavisno od limitType

	approxBytes int // procena trenutne zauzetosti, u bajtovima
}

// New pravi prazan Memtable sa zadatim limitom. Za limitType=LimitByCount
// limit je maksimalan broj ključeva; za LimitByMemoryKB, limit je
// maksimalno zauzeće u KB.
func New(limitType LimitType, limit int) *Memtable {
	return &Memtable{
		data:      make(map[string]entry),
		limitType: limitType,
		limit:     limit,
	}
}

func entrySize(key []byte, e entry) int {
	return len(key) + len(e.value)
}

// Put dodaje ili ažurira ključ.
func (m *Memtable) Put(key, value []byte) {
	if old, exists := m.data[string(key)]; exists {
		m.approxBytes -= entrySize(key, old)
	}
	newEntry := entry{value: value, tombstone: false}
	m.data[string(key)] = newEntry
	m.approxBytes += entrySize(key, newEntry)
}

// Delete logički briše ključ (ostavlja tombstone umesto da ga ukloni).
func (m *Memtable) Delete(key []byte) {
	if old, exists := m.data[string(key)]; exists {
		m.approxBytes -= entrySize(key, old)
	}
	newEntry := entry{tombstone: true}
	m.data[string(key)] = newEntry
	m.approxBytes += entrySize(key, newEntry)
}

// Get vraća vrednost i da li je pronađena. found=false znači "ključa
// uopšte nema", što je različito od "ključ je obrisan" (tombstone=true).
func (m *Memtable) Get(key []byte) (value []byte, tombstone bool, found bool) {
	e, ok := m.data[string(key)]
	if !ok {
		return nil, false, false
	}
	return e.value, e.tombstone, true
}

// Len vraća broj ključeva trenutno u Memtable-u (uključujući tombstone-e).
func (m *Memtable) Len() int {
	return len(m.data)
}

// IsFull vraća da li je Memtable dostigao definisani limit — signal da
// je vreme za flush u SSTable.
func (m *Memtable) IsFull() bool {
	switch m.limitType {
	case LimitByCount:
		return len(m.data) >= m.limit
	case LimitByMemoryKB:
		return m.approxBytes >= m.limit*1024
	default:
		return false
	}
}

// Entry je javna reprezentacija jednog zapisa, sa ključem uključenim
// (za razliku od internog entry koji ključ čuva samo kao ključ mape).
type Entry struct {
	Key       []byte
	Value     []byte
	Tombstone bool
}

// Entries vraća sve zapise iz Memtable-a, bez određenog redosleda.
func (m *Memtable) Entries() []Entry {
	result := make([]Entry, 0, len(m.data))
	for k, e := range m.data {
		result = append(result, Entry{Key: []byte(k), Value: e.value, Tombstone: e.tombstone})
	}
	return result
}
