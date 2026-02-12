package main

import (
	"fmt"
	"iter"
	"log"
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

type LSMTree struct {
	c0 memComponent
	c  []component

	maxBlockSize     int64
	maxKeySize       int64
	maxComponentSize int
	r                int
	bPlusTreeWidth   int

	ctr int
}

func CreateLSMTree(componentNum int, maxBlockSize, maxKeySize int64, maxComponentSize, r int, bPlusTreeWidth int) *LSMTree {
	c := make([]component, componentNum-1)
	for i := range c {
		c[i] = *CreateSSTable(CreateBPlusTree(1), CreateBPlusTree(1), fmt.Sprintf("C%d", i+1), maxBlockSize)
	}
	return &LSMTree{
		CreateBPlusTree(bPlusTreeWidth),
		c, maxBlockSize,
		maxKeySize,
		maxComponentSize,
		r,
		bPlusTreeWidth,
		0,
	}
}

func (tree *LSMTree) Find(key string) []byte {
	if value := tree.c0.Find(key); value != nil {
		return unMark(value)
	}
	for _, comp := range tree.c {
		if value := comp.Find(key); value != nil {
			return unMark(value)
		}
	}
	return nil
}

func (tree *LSMTree) FindRange(key1, key2 string) (keys []string, values [][]byte) {
	keys, values = []string{}, [][]byte{}
	bpt := CreateBPlusTree(100)
	for i := len(tree.c) - 1; i >= 0; i-- {
		ks, vs := tree.c[i].FindRange(key1, key2)
		for j := 0; j < len(ks); j++ {
			bpt.Insert(ks[j], vs[j])
		}
	}
	ks, vs := tree.c0.FindRange(key1, key2)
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
		return
	}
	tree.c0.Insert(key, markedValue)
	msize := tree.maxComponentSize
	if tree.c0.Size() >= msize { // overflow
		tree.c[0] = CreateSSTable(tree.c0, tree.c[0], fmt.Sprintf("C1-v%d", tree.ctr), tree.maxBlockSize)
		tree.ctr++
		tree.c0 = CreateBPlusTree(tree.bPlusTreeWidth)
	}
	for i := 0; i < len(tree.c)-1; i++ {
		msize *= tree.r
		if tree.c[i].Size() >= msize { // overflow
			tree.c[i+1] = CreateSSTable(tree.c[i], tree.c[i+1], fmt.Sprintf("C%d-v%d", i+2, tree.ctr), tree.maxBlockSize)
			tree.ctr++
		}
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
