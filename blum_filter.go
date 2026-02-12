package main

import (
	"fmt"
	"hash/maphash"
)

type BlumFilter struct {
	array            []byte
	hashFunctionsNum int
	h                maphash.Hash
}

func CreateBlumFilter(arraySize, hashFunctionsNum int) *BlumFilter {
	return &BlumFilter{make([]byte, arraySize), hashFunctionsNum, maphash.Hash{}}
}

func (bf *BlumFilter) hash(key []byte, i int) (hash uint64) {
	bf.h.WriteString(fmt.Sprintf("%s%d", string(key), i))
	hash = bf.h.Sum64()
	bf.h.Reset()
	return
}

func (bf *BlumFilter) Add(key []byte) {
	for i := 0; i < bf.hashFunctionsNum; i++ {
		bf.array[bf.hash(key, i)%uint64(len(bf.array))] = 1
	}
}

func (bf *BlumFilter) Check(key []byte) bool {
	for i := 0; i < bf.hashFunctionsNum; i++ {
		if bf.array[bf.hash(key, i)%uint64(len(bf.array))] == 0 {
			return false
		}
	}
	return true
}
