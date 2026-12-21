package ui

import "sync"

// Memoizzazione dei frammenti di UI costosi da rendere (lipgloss calcola
// larghezze e colori a ogni Render) ma identici da un frame al successivo.
// Le funzioni memoizzate sono pure rispetto alla chiave; la cache viene
// azzerata quando cambia il tema, perché gli stili vengono ricreati.

const memoMaxEntries = 2048

var (
	memoMu  sync.Mutex
	memoMap = make(map[string]string)
)

func memoize(key string, build func() string) string {
	memoMu.Lock()
	if v, ok := memoMap[key]; ok {
		memoMu.Unlock()
		return v
	}
	memoMu.Unlock()

	v := build()

	memoMu.Lock()
	if len(memoMap) >= memoMaxEntries {
		memoMap = make(map[string]string)
	}
	memoMap[key] = v
	memoMu.Unlock()
	return v
}

func resetMemo() {
	memoMu.Lock()
	memoMap = make(map[string]string)
	memoMu.Unlock()
}

// memoHash produces a compact FNV-1a key from rendered parts so the cache does
// not retain copies of large box bodies as map keys.
func memoHash(parts ...string) uint64 {
	const offset = 14695981039346656037
	const prime = 1099511628211
	var h uint64 = offset
	for _, part := range parts {
		for i := 0; i < len(part); i++ {
			h ^= uint64(part[i])
			h *= prime
		}
		h ^= 0xff
		h *= prime
	}
	return h
}
