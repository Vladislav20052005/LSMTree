package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"time"
)

// TODO:
// binary search in find*
// mutexes
// blum_filters
// Benchmarks
// merge policies*

func TestLSMTree() {

}

func Benchmarks() {
	lsmTree := CreateLSMTree(
		5,
		1024*64,
		32,
		1000,
		2,
		100,
	)

	fmt.Println("---------Test Insert-----------")
	num := 1_000_000
	someKeys := make([]string, 0, 100_000)

	start := time.Now()
	for i := 0; i < num; i++ {
		k := make([]byte, 16)
		_, err := rand.Read(k)
		if err != nil {
			log.Fatal(err)
		}
		v := make([]byte, 16)
		_, err = rand.Read(v)
		if err != nil {
			log.Fatal(err)
		}
		lsmTree.Insert(string(k), v)
		if i%10 == 0 {
			someKeys = append(someKeys, string(k))
		}
		if i%1000 == 0 {
			fmt.Println("i : ", i)
		}

	}
	elapsed := time.Since(start)
	fmt.Println("Time : ", elapsed)
	fmt.Println("---------Test Find-----------")
	fmt.Println("---------Test Insert-----------")
	fmt.Println("---------Test Insert + Find-----------")
}

func TestBPlusTree() {
	fmt.Println("---------TestBPlusTree-----------")

	bpt := CreateBPlusTree(2)
	bpt.Insert("123123", []byte("a"))
	bpt.Insert("1", []byte("b"))
	bpt.Insert("2", []byte("c"))
	bpt.Insert("7", []byte("223"))
	bpt.Insert("4", []byte("444"))
	bpt.Insert("5", []byte("b"))
	bpt.Insert("6", []byte("c"))
	bpt.Insert("11", []byte("223"))
	bpt.Insert("8", []byte("444"))
	bpt.Insert("9", []byte("b"))
	bpt.Insert("10", []byte("c"))
	bpt.Insert("11", []byte("223"))
	bpt.Insert("42", []byte("444"))
	bpt.Insert("5", []byte("Guess?"))
	for k, v := range bpt.All() {
		fmt.Println(k, string(v))
	}
	fmt.Println(string(bpt.Find("123123")))
	fmt.Println(string(bpt.Find("5")))
	//bpt.Inspect()

}

func main() {
	/*lsmTree := CreateLSMTree(5)

	fmt.Println("Test1")

	lsmTree.Insert("9", []byte("445"))
	lsmTree.Insert("1", []byte("a"))
	lsmTree.Insert("2", []byte("b"))
	lsmTree.Insert("3", []byte("c"))
	lsmTree.Insert("6", []byte("d"))
	lsmTree.Insert("5", []byte("e"))
	lsmTree.Insert("4", []byte("f"))
	lsmTree.Delete("9")
	fmt.Println(string(lsmTree.Find("9")))
	fmt.Println(string(lsmTree.Find("6")))
	fmt.Println(lsmTree.FindRange("2", "a"))*/
	Benchmarks()

}
