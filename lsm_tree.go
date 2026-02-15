package main

import (
	"fmt"
	"iter"
	"log"
	"sync"
)

type component interface {
	Find(key string) []byte
	FindRange(key1, key2 string) (keys []string, values [][]byte)
	All() iter.Seq2[string, []byte]
	Size() int
}

type memComponent interface {
	Insert(key string, value []byte) bool
	component
}

// RAM usage for i-th component <= (maxBlockSize + (maxKeySize+8) * ((maxComponentSize * r**i) / maxBlockSize))

type LSMTree struct {
	cmem  memComponent
	cdisk []component
	mus   []sync.RWMutex

	versions []int

	maxBlockSize     int64
	maxKeySize       int64
	maxComponentSize int
	r                int
	bPlusTreeWidth   int

	bfSize int
	bfNum  int
}

func CreateLSMTree(
	componentNum int,
	maxBlockSize,
	maxKeySize int64,
	maxComponentSize,
	r int,
	bPlusTreeWidth int,

	bfSize int,
	bfNum int,

) *LSMTree {
	cdisk := make([]component, componentNum-1)
	versions := make([]int, componentNum-1)
	for i := range cdisk {
		cdisk[i] = CreateSSTable(CreateBPlusTree(1), CreateBPlusTree(1), fmt.Sprintf("C%d-v0", i+1), maxBlockSize, CreateBlumFilter(bfSize, bfNum))
		versions[i] = 1
	}
	return &LSMTree{
		CreateBPlusTree(bPlusTreeWidth),
		cdisk,
		make([]sync.RWMutex, componentNum),
		versions,
		maxBlockSize,
		maxKeySize,
		maxComponentSize,
		r,
		bPlusTreeWidth,
		bfSize,
		bfNum,
	}
}

func (tree *LSMTree) Find(key string) []byte {
	tree.mus[0].RLock()
	if value := tree.cmem.Find(key); value != nil {
		tree.mus[0].RUnlock()
		return unMark(value)
	}
	tree.mus[0].RUnlock()
	for i, comp := range tree.cdisk {
		tree.mus[i+1].RLock()
		defer tree.mus[i+1].RUnlock()
		if value := comp.Find(key); value != nil {
			return unMark(value)
		}
	}
	return nil
}

func (tree *LSMTree) FindRange(key1, key2 string) (keys []string, values [][]byte) {
	keys, values = []string{}, [][]byte{}
	bpt := CreateBPlusTree(100)
	for i := len(tree.cdisk) - 1; i >= 0; i-- {
		tree.mus[i+1].RLock()
		ks, vs := tree.cdisk[i].FindRange(key1, key2)
		tree.mus[i+1].RUnlock()
		for j := 0; j < len(ks); j++ {
			bpt.Insert(ks[j], vs[j])
		}
	}
	tree.mus[0].RLock()
	ks, vs := tree.cmem.FindRange(key1, key2)
	tree.mus[0].RUnlock()
	for j := 0; j < len(ks); j++ {
		bpt.Insert(ks[j], vs[j])
	}

	for k, v := range bpt.All() {
		v = unMark(v)
		if v == nil {
			continue
		}
		keys = append(keys, k)
		values = append(values, v)
	}
	return
}

func (tree *LSMTree) insertDelete(key string, markedValue []byte) {
	if int64(len([]byte(key))) > tree.maxKeySize {
		log.Fatal("Key is too big")
	}
	tree.mus[0].Lock()
	tree.mus[1].Lock()
	tree.cmem.Insert(key, markedValue)
	msize := tree.maxComponentSize
	if tree.cmem.Size() >= msize { // overflow
		newTable := CreateSSTable(tree.cmem, tree.cdisk[0], fmt.Sprintf("C1-v%d", tree.versions[0]), tree.maxBlockSize, CreateBlumFilter(tree.bfSize, tree.bfNum))
		tree.cdisk[0].(*SSTable).ClearData()
		tree.cdisk[0] = newTable
		tree.versions[0]++
		tree.cmem = CreateBPlusTree(tree.bPlusTreeWidth)
	}
	tree.mus[0].Unlock()
	tree.mus[1].Unlock()
	for i := 0; i < len(tree.cdisk)-1; i++ {
		tree.mus[i+1].Lock()
		tree.mus[i+2].Lock()
		msize *= tree.r
		if tree.cdisk[i].Size() >= msize { // overflow
			newTable := CreateSSTable(tree.cdisk[i], tree.cdisk[i+1], fmt.Sprintf("C%d-v%d", i+2, tree.versions[i+1]), tree.maxBlockSize, CreateBlumFilter(tree.bfSize, tree.bfNum))
			tree.cdisk[i+1].(*SSTable).ClearData()
			tree.cdisk[i+1] = newTable
			tree.versions[i+1]++
			tree.cdisk[i].(*SSTable).ClearData()
			tree.cdisk[i] = CreateSSTable(CreateBPlusTree(1), CreateBPlusTree(1), fmt.Sprintf("C%d-v%d(empty)", i+1, tree.versions[i]), tree.maxBlockSize, CreateBlumFilter(tree.bfSize, tree.bfNum))
		}
		tree.mus[i+1].Unlock()
		tree.mus[i+2].Unlock()
	}

}

func markInsert(value []byte) []byte {
	return append(value, 0)
}

func markDelete() []byte {
	return []byte{1}
}

func unMark(value []byte) []byte {
	if len(value) == 0 || (len(value) == 1 && value[0] == 1) {
		return nil
	}
	return value[:len(value)-1]
}

func (tree *LSMTree) Insert(key string, value []byte) {
	tree.insertDelete(key, markInsert(value))
}

func (tree *LSMTree) Delete(key string) {
	tree.insertDelete(key, markDelete())
}

func (tree *LSMTree) ClearData() {
	for _, comp := range tree.cdisk {
		comp.(*SSTable).ClearData()
	}
}
