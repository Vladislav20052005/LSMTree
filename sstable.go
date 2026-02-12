package main

import (
	"encoding/binary"
	"io"
	"iter"
	"log"
	"os"
)

// [datablock]keyRangeblock
// datablock = [len(key)|len(value)|key|value] (< maxBlockSize)
// keyRangeblock = [len(key)|key|offset]

type rwfile struct {
	file     *os.File
	fileName string

	maxBlockSize int64
	wbuffer      []byte
}

func (f *rwfile) Write(key string, value []byte) (bytesWritten int64, endOfBlock bool) {
	bytesWritten = int64(16 + (len([]byte(key)) + len([]byte(value))))
	endOfBlock = false

	if bytesWritten > f.maxBlockSize {
		log.Fatal("To big key value to write")
		bytesWritten = 0
		return
	}
	if int64(len(f.wbuffer))+bytesWritten > f.maxBlockSize {
		f.file.Write(f.wbuffer)
		f.wbuffer = nil
		f.wbuffer = make([]byte, 0)
		endOfBlock = true
	}

	lenBuffer := make([]byte, 16)
	binary.LittleEndian.PutUint64(lenBuffer[0:8], uint64(len([]byte(key))))
	binary.LittleEndian.PutUint64(lenBuffer[8:16], uint64(len([]byte(value))))
	f.wbuffer = append(f.wbuffer, lenBuffer...)
	f.wbuffer = append(f.wbuffer, []byte(key)...)
	f.wbuffer = append(f.wbuffer, []byte(value)...)
	return
}

func (f *rwfile) Flush() {
	f.file.Write(f.wbuffer)
	f.wbuffer = nil
	f.wbuffer = make([]byte, 0)
}

func (f *rwfile) Read(from, to int64) iter.Seq2[string, []byte] {
	buffer := make([]byte, to-from)
	return func(yield func(string, []byte) bool) {
		_, err := f.file.Seek(from, io.SeekStart)
		if err != nil {
			log.Fatal("While seek ", err)
			return
		}
		//buffer := make([]byte, to-from)
		_, err = f.file.Read(buffer)
		if err != nil {
			log.Fatal("While read ", err, from, to)
			return
		}
		var ptr uint64 = 0
		for ptr < uint64(len(buffer)) {
			keyLen := binary.LittleEndian.Uint64(buffer[ptr : ptr+8])
			valueLen := binary.LittleEndian.Uint64(buffer[ptr+8 : ptr+16])
			ptr += 16
			key := string(buffer[ptr : ptr+keyLen])
			ptr += keyLen
			value := buffer[ptr : ptr+valueLen]
			ptr += valueLen

			if !yield(key, value) {
				buffer = nil
				return
			}
		}
		buffer = nil
	}
}

type SSTable struct { // array of key,value blocks + key ranges block
	size      int
	keyRanges []string
	offsets   []int64

	f  rwfile
	bf BlumFilter
}

func CreateSSTable(c1, c2 component, fileName string, maxBlockSize int64) *SSTable {

	file, err := os.Create(fileName)
	if err != nil {
		log.Fatal("Error creating file:", err)
	}

	f := rwfile{file, fileName, maxBlockSize, []byte{}}

	keyRanges := []string{}
	offsets := []int64{}
	offsets = append(offsets, 0)

	next1, stop1 := iter.Pull2(c1.All())
	defer stop1()
	next2, stop2 := iter.Pull2(c2.All())
	defer stop2()
	k1, v1, ok1 := next1()
	k2, v2, ok2 := next2()

	var writtenByteAll int64 = 0
	var size int = 0
	write := func(k string, v []byte) {
		bytesWritten, endOfBlock := f.Write(k, v)
		if endOfBlock {
			keyRanges = append(keyRanges, k)
			offsets = append(offsets, int64(writtenByteAll))
		}
		writtenByteAll += bytesWritten
		size++
	}

	for {
		if !ok1 && !ok2 {
			break
		}
		if ok1 && ok2 && k1 == k2 {
			write(k1, v1)
			k1, v1, ok1 = next1()
			k2, v2, ok2 = next2()
		}
		if !ok2 || k1 < k2 {
			write(k1, v1)
			k1, v1, ok1 = next1()
		} else {
			write(k2, v2)
			k2, v2, ok2 = next2()
		}

	}
	f.Flush()
	offsets = append(offsets, int64(writtenByteAll))

	// write key range on disk

	return &SSTable{size, keyRanges, offsets, f, *CreateBlumFilter(1024*1024, 1024)}
}

func (table SSTable) DeleteSSTable() {
	table.f.file.Close()
	err := os.Remove(table.f.fileName)
	if err != nil {
		log.Fatal("Error closing file:", err)
	}
}

func (table SSTable) Find(key string) []byte {
	var foundIndex int64 = int64(len(table.keyRanges))
	for i, currKey := range table.keyRanges {
		if key < currKey {
			foundIndex = int64(i)
			break
		}
	}

	for k, v := range table.f.Read(table.offsets[foundIndex], table.offsets[foundIndex+1]) {
		if key == k {
			return v
		}
	}
	return nil
}

func (table SSTable) FindRange(key1, key2 string) (keys []string, values [][]byte) {
	var foundIndex1 int64 = int64(len(table.keyRanges))
	for i, currKey := range table.keyRanges {
		if key1 < currKey {
			foundIndex1 = int64(i)
			break
		}
	}

	keys = []string{}
	values = [][]byte{}
	for i := foundIndex1; i < int64(len(table.offsets)-1); i++ {
		for k, v := range table.f.Read(table.offsets[i], table.offsets[i+1]) {
			if k >= key2 {
				return
			}
			if k >= key1 {
				keys = append(keys, k)
				values = append(values, v)
			}
		}
	}

	return
}

func (table SSTable) All() iter.Seq2[string, []byte] {
	return func(yield func(string, []byte) bool) {
		for i := 0; i < len(table.offsets)-1; i++ {
			if table.offsets[i+1]-table.offsets[i] > table.f.maxBlockSize {
				log.Fatal("r ", table.offsets)
				return
			}
			for k, v := range table.f.Read(table.offsets[i], table.offsets[i+1]) {
				if !yield(k, v) {
					return
				}
			}
		}
	}
}

func (table SSTable) Size() int {
	return table.size
}
