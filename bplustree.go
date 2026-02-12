package main

import (
	"iter"
)

type node struct {
	leaf       bool
	keyNum     int
	keys       []string
	values     [][]byte
	c          []*node
	neightbour *node
	parent     *node
}

func createNode(maxSize int, leaf bool) *node {
	return &node{
		leaf,
		0,
		make([]string, maxSize),
		make([][]byte, maxSize),
		make([]*node, maxSize+1),
		nil,
		nil,
	}
}

func (tree *node) find(key string) *node {
	return nil
}

type BPlusTree struct {
	t    int
	root *node
	size int
}

func CreateBPlusTree(t int) *BPlusTree {
	return &BPlusTree{t, createNode(2*t, true), 0}
}

func (tree *BPlusTree) findLeaf(key string) (*node, int, bool) {
	currNode := tree.root
	for !currNode.leaf {
		found := false
		for i := 0; i < currNode.keyNum; i++ {
			currKey := currNode.keys[i]
			if key < currKey {
				currNode = currNode.c[i]
				found = true
				break
			}
		}
		if !found {
			currNode = currNode.c[currNode.keyNum]
		}
	}
	for i := 0; i < currNode.keyNum; i++ {
		currKey := currNode.keys[i]
		if key == currKey {
			return currNode, i, true
		}
		if key < currKey {
			return currNode, i, false
		}
	}
	return currNode, currNode.keyNum, false
}

func (tree *BPlusTree) Find(key string) []byte {
	leaf, index, exact := tree.findLeaf(key)
	if exact {
		return leaf.values[index]
	}
	return nil
}

func (tree *BPlusTree) Insert(key string, value []byte) bool {
	leaf, index, exact := tree.findLeaf(key)
	if exact {
		leaf.values[index] = value
		return false
	}

	for i := leaf.keyNum; i >= index+1; i-- {
		leaf.keys[i] = leaf.keys[i-1]
		leaf.values[i] = leaf.values[i-1]
	}

	leaf.keys[index] = key
	leaf.values[index] = value
	leaf.keyNum++

	if leaf.keyNum == 2*tree.t {
		tree.split(leaf)
	}
	tree.size++
	return true
}

func (tree *BPlusTree) split(currNode *node) {
	newNode := createNode(2*tree.t, false)

	newNode.neightbour = currNode.neightbour
	currNode.neightbour = newNode

	midKey := currNode.keys[tree.t]
	newNode.keyNum = tree.t - 1
	currNode.keyNum = tree.t
	for i := 0; i < newNode.keyNum; i++ {
		newNode.keys[i] = currNode.keys[i+tree.t+1]
		newNode.values[i] = currNode.values[i+tree.t+1]
		newNode.c[i] = currNode.c[i+tree.t+1]
	}
	newNode.c[newNode.keyNum] = currNode.c[2*tree.t]

	if currNode.leaf {
		newNode.keyNum++
		newNode.leaf = true

		for i := newNode.keyNum; i >= 1; i-- {
			newNode.keys[i] = newNode.keys[i-1]
			newNode.values[i] = newNode.values[i-1]
		}
		newNode.keys[0] = currNode.keys[tree.t]
		newNode.values[0] = currNode.values[tree.t]
	}

	if currNode == tree.root {
		tree.root = createNode(2*tree.t, false)
		tree.root.keys[0] = midKey
		tree.root.c[0] = currNode
		tree.root.c[1] = newNode
		tree.root.keyNum = 1
		currNode.parent = tree.root
		newNode.parent = tree.root
	} else {
		newNode.parent = currNode.parent
		parent := currNode.parent

		pos := 0
		for pos < parent.keyNum && parent.keys[pos] < midKey {
			pos++
		}
		for i := parent.keyNum; i >= pos+1; i-- {
			parent.keys[i] = parent.keys[i-1]
		}
		for i := parent.keyNum + 1; i >= pos+2; i-- {
			parent.c[i] = parent.c[i-1]
		}
		parent.keys[pos] = midKey
		parent.c[pos+1] = newNode
		parent.keyNum++

		if parent.keyNum == 2*tree.t {
			tree.split(parent)
		}
	}
}

func (tree *BPlusTree) FindRange(key1, key2 string) (keys []string, values [][]byte) {
	keys, values = []string{}, [][]byte{}
	leaf, index, _ := tree.findLeaf(key1)
	currNode := leaf
	for ; ; currNode = currNode.neightbour {
		i := 0
		if currNode == leaf {
			i = index
		}
		for ; i < currNode.keyNum; i++ {
			if currNode.keys[i] >= key2 {
				return
			}
			keys = append(keys, currNode.keys[i])
			values = append(values, currNode.values[i])
		}
		if currNode.neightbour == nil {
			return
		}
	}
}

func (tree *BPlusTree) All() iter.Seq2[string, []byte] {
	return func(yield func(string, []byte) bool) {
		currNode := tree.root
		for ; !currNode.leaf; currNode = currNode.c[0] {
		}
		for ; ; currNode = currNode.neightbour {
			for i := 0; i < currNode.keyNum; i++ {
				if !yield(currNode.keys[i], currNode.values[i]) {
					return
				}
			}
			if currNode.neightbour == nil {
				break
			}
		}
	}
}

func (tree *BPlusTree) Size() int {
	return tree.size
}
