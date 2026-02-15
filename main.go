package main

import (
	"fmt"
	"log"
	"math/rand"
	"slices"
	"sort"
	"sync"
	"time"
)

var r *rand.Rand
var mu sync.Mutex

func generateByteslice(length int) []byte {
	mu.Lock()
	defer mu.Unlock()
	k := make([]byte, length)
	_, err := r.Read(k)
	if err != nil {
		log.Fatal(err)
	}
	return k
}

func generateInt(max int) int {
	mu.Lock()
	defer mu.Unlock()
	return r.Intn(max)
}

type dummykv struct {
	keys   []string
	values [][]byte

	mu sync.RWMutex
}

func (d *dummykv) RandomKV() (string, []byte) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if len(d.keys) == 0 {
		return "", nil
	}
	g := generateInt(len(d.keys))
	return d.keys[g], d.values[g]
}

func (d *dummykv) Insert(k string, v []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := 0; i < len(d.keys); i++ {
		if d.keys[i] == k {
			d.values[i] = v
			return
		}
	}
	d.keys = append(d.keys, k)
	d.values = append(d.values, v)
}

func (d *dummykv) Find(k string) []byte {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for i := 0; i < len(d.keys); i++ {
		if d.keys[i] == k {
			return d.values[i]
		}
	}
	return nil
}

func (d *dummykv) FindRange(k1, k2 string) ([]string, [][]byte) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	type pair struct {
		k string
		v []byte
	}

	rpairs := []pair{}
	for i := 0; i < len(d.keys); i++ {
		if k1 <= d.keys[i] && d.keys[i] < k2 {
			rpairs = append(rpairs, pair{k: d.keys[i], v: d.values[i]})
		}
	}

	sort.Slice(rpairs, func(i, j int) bool {
		return rpairs[i].k < rpairs[j].k
	})

	rkeys, rvalues := make([]string, len(rpairs)), make([][]byte, len(rpairs))
	for i := 0; i < len(rpairs); i++ {
		rkeys[i] = rpairs[i].k
		rvalues[i] = rpairs[i].v
	}
	return rkeys, rvalues
}

func (d *dummykv) Delete(k string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	index := -1
	for i := 0; i < len(d.keys); i++ {
		if d.keys[i] == k {
			index = i
		}
	}
	if index == -1 {
		return
	}
	d.keys = slices.Delete(d.keys, index, index+1)
	d.values = slices.Delete(d.values, index, index+1)
}

func TestLSMTree() {

	{
		fmt.Println("-----Test-----")

		lsmTree := CreateLSMTree(
			10,
			1024*64,
			32,
			500,
			7,
			10,
			64,
			32,
		)

		d := dummykv{[]string{}, [][]byte{}, sync.RWMutex{}}
		insertNum, findNum, deleteNum, findRangeNum := 0, 0, 0, 0

		num := 25_000
		for i := 0; i < num; i++ {
			g := generateInt(5)
			if g <= 1 {
				k, v := string(generateByteslice(16)), generateByteslice(16)
				lsmTree.Insert(k, v)
				d.Insert(k, v)
				insertNum++
			} else if g == 2 {
				if generateInt(10) == 0 {
					k := string(generateByteslice(16))
					if !slices.Equal(lsmTree.Find(k), d.Find(k)) {
						log.Fatal("Non-equal Find")
					}
				} else {
					k, v := d.RandomKV()
					if v == nil {
						continue
					}
					if !slices.Equal(lsmTree.Find(k), v) {
						log.Fatal("Non-equal Find")
					}
				}
				findNum++
			} else if g == 3 {
				if generateInt(20) == 0 {
					k := string(generateByteslice(16))
					lsmTree.Delete(k)
					d.Delete(k)
				} else {
					k, v := d.RandomKV()
					if v == nil {
						continue
					}
					lsmTree.Delete(k)
					d.Delete(k)
				}
				deleteNum++
			} else {
				if generateInt(2) == 0 {
					k1, k2 := string(generateByteslice(16)), string(generateByteslice(16))
					if k2 < k1 {
						k1, k2 = k2, k1
					}
					ks1, vs1 := lsmTree.FindRange(k1, k2)
					ks2, vs2 := d.FindRange(k1, k2)
					if len(ks1) != len(ks2) || len(vs1) != len(vs2) {
						log.Fatal("Non-equal len FindRange(0)\n")
					}
					for i := 0; i < len(ks1); i++ {
						if ks1[i] != ks2[i] || !slices.Equal(vs1[i], vs2[i]) {
							log.Fatal("Non-equal FindRange(0)\n")
						}
					}
				} else {
					k1, v1 := d.RandomKV()
					if v1 == nil {
						continue
					}
					k2, v2 := d.RandomKV()
					if v2 == nil {
						continue
					}
					if k2 < k1 {
						k1, k2 = k2, k1
					}
					ks1, vs1 := lsmTree.FindRange(k1, k2)
					ks2, vs2 := d.FindRange(k1, k2)
					if len(ks1) != len(ks2) || len(vs1) != len(vs2) {
						log.Fatal("Non-equal len FindRange\n")
					}
					for i := 0; i < len(ks1); i++ {
						if ks1[i] != ks2[i] || !slices.Equal(vs1[i], vs2[i]) {
							log.Fatal("Non-equal FindRange\n")
						}
					}
				}
				findRangeNum++
			}

		}

		fmt.Println("-----Test is completed, LSM works correctly-----")
		fmt.Println("insertNum, findNum, deleteNum, findRangeNum")
		fmt.Println(insertNum, findNum, deleteNum, findRangeNum)
	}

	{
		fmt.Println("-----Test parallel-----")

		lsmTree := CreateLSMTree(
			10,
			1024*64,
			32,
			500,
			7,
			10,
			64,
			32,
		)

		d := dummykv{[]string{}, [][]byte{}, sync.RWMutex{}}
		wg := sync.WaitGroup{}
		num := 25_000
		for i := 0; i < num; i++ {
			wg.Go(func() {
				g := generateInt(5)
				if g <= 1 {
					k, v := string(generateByteslice(16)), generateByteslice(16)
					lsmTree.Insert(k, v)
					d.Insert(k, v)
				} else if g == 2 {
					if generateInt(10) == 0 {
						k := string(generateByteslice(16))
						lsmTree.Find(k)
					} else {
						k, v := d.RandomKV()
						if v == nil {
							return
						}
						lsmTree.Find(k)
					}
				} else if g == 3 {
					if generateInt(20) == 0 {
						k := string(generateByteslice(16))
						lsmTree.Delete(k)
						d.Delete(k)
					} else {
						k, v := d.RandomKV()
						if v == nil {
							return
						}
						lsmTree.Delete(k)
						d.Delete(k)
					}
				} else {
					if generateInt(2) == 0 {
						k1, k2 := string(generateByteslice(16)), string(generateByteslice(16))
						if k2 < k1 {
							k1, k2 = k2, k1
						}
						lsmTree.FindRange(k1, k2)
					} else {
						k1, v1 := d.RandomKV()
						if v1 == nil {
							return
						}
						k2, v2 := d.RandomKV()
						if v2 == nil {
							return
						}
						if k2 < k1 {
							k1, k2 = k2, k1
						}
						lsmTree.FindRange(k1, k2)
					}
				}
			})

		}
		wg.Wait()
		for i := 0; i < num; i++ {
			func() {
				k, v := d.RandomKV()
				if v == nil {
					return
				}
				if !slices.Equal(lsmTree.Find(k), v) {
					log.Fatal("Non-equal Find")
				}
			}()

		}
		fmt.Println("-----Test parallel is completed, LSM works correctly-----")
	}
}

func Benchmarks() {
	lsmTree := CreateLSMTree(
		7,
		1024*64,
		32,
		1000,
		10,
		100,
		1024*128,
		8,
	)

	someKeys := make([]string, 0, 64000)
	{
		fmt.Println("---------Benchmark Insert-----------")
		num := 1024 * 1024
		start := time.Now()
		for i := 0; i < num; i++ {
			k, v := string(generateByteslice(16)), generateByteslice(256)
			lsmTree.Insert(k, v)
			if i%(num/1024) == 0 {
				someKeys = append(someKeys, k)
			}
		}
		elapsed := time.Since(start)
		fmt.Println("Time : ", elapsed)
		fmt.Println(int(elapsed.Microseconds())/num, "mcs per operation")
	}

	{
		fmt.Println("---------Benchmark Find-----------")
		num := 100_000

		start := time.Now()
		for i := 0; i < num; i++ {
			func() {
				if generateInt(2) == 0 {
					k := string(generateByteslice(16))
					lsmTree.Find(k)
				} else {
					lsmTree.Find(someKeys[generateInt(len(someKeys))])
				}
			}()

		}
		elapsed := time.Since(start)
		fmt.Println("Time : ", elapsed)
		fmt.Println(elapsed.Microseconds()/int64(num), "mcs per operation")
	}

	{
		fmt.Println("---------Benchmark FindRange-----------")
		num := 50

		start := time.Now()
		for i := 0; i < num; i++ {
			func() {
				k1, k2 := string(generateByteslice(16)), string(generateByteslice(16))
				lsmTree.FindRange(k1, k2)

			}()

		}
		elapsed := time.Since(start)
		fmt.Println("Time : ", elapsed)
		fmt.Println(int(elapsed.Microseconds())/num, "mcs per operation")
	}

	lsmTree.ClearData()
}

func TestBPlusTree() {
	{
		fmt.Println("---------Test BPlusTree-----------")

		bpt := CreateBPlusTree(2)

		d := dummykv{[]string{}, [][]byte{}, sync.RWMutex{}}
		insertNum, findNum, findRangeNum := 0, 0, 0

		num := 3
		for i := 0; i < num; i++ {
			g := generateInt(4)
			if g <= 1 {
				k, v := string(fmt.Sprintf("%d", generateInt(100000))), generateByteslice(16)
				bpt.Insert(k, v)
				d.Insert(k, v)
				insertNum++
			} else if g == 2 {
				if generateInt(10) == 0 {
					k := string(generateByteslice(16))
					if !slices.Equal(bpt.Find(k), d.Find(k)) {
						log.Fatal("Non-equal Find(0)", k)
					}
				} else {
					if len(d.keys) == 0 {
						continue
					}
					k, v := d.RandomKV()
					if !slices.Equal(bpt.Find(k), v) {
						log.Fatal("Non-equal Find", bpt.Find(k), v)
					}
				}
				findNum++
			} else {
				if generateInt(2) == 0 {
					k1, k2 := string(generateByteslice(16)), string(generateByteslice(16))
					if k2 < k1 {
						k1, k2 = k2, k1
					}
					ks1, vs1 := bpt.FindRange(k1, k2)
					ks2, vs2 := d.FindRange(k1, k2)
					if len(ks1) != len(ks2) || len(vs1) != len(vs2) {
						log.Fatal("Non-equal len FindRange(0)\n")
					}
					for i := 0; i < len(ks1); i++ {
						if ks1[i] != ks2[i] || !slices.Equal(vs1[i], vs2[i]) {
							log.Fatal("Non-equal FindRange(0)\n")
						}
					}
				} else {
					if len(d.keys) == 0 {
						continue
					}
					k1, _ := d.RandomKV()
					k2, _ := d.RandomKV()
					if k2 < k1 {
						k1, k2 = k2, k1
					}
					ks1, vs1 := bpt.FindRange(k1, k2)
					ks2, vs2 := d.FindRange(k1, k2)
					if len(ks1) != len(ks2) || len(vs1) != len(vs2) {
						log.Fatal("Non-equal len FindRange\n")
					}
					for i := 0; i < len(ks1); i++ {
						if ks1[i] != ks2[i] || !slices.Equal(vs1[i], vs2[i]) {
							log.Fatal("Non-equal FindRange\n")
						}
					}
				}
				findRangeNum++
			}

		}

	}

	{
		fmt.Println("---------Test BPlusTree parallel-----------")

		bpt := CreateBPlusTree(5)

		d := dummykv{[]string{}, [][]byte{}, sync.RWMutex{}}
		var wg sync.WaitGroup
		num := 30000
		for i := 0; i < num; i++ {
			g := generateInt(4)
			if g <= 1 {
				wg.Go(func() {
					k, v := string(generateByteslice(16)), generateByteslice(16)
					bpt.Insert(k, v)
					d.Insert(k, v)
				})
			} else if g == 2 {
				wg.Go(func() {
					if generateInt(10) == 0 {
						k := string(generateByteslice(16))
						bpt.Find(k)
					} else {
						k, v := d.RandomKV()
						if v == nil {
							return
						}
						bpt.Find(k)
					}
				})
			} else {
				wg.Go(func() {
					if generateInt(2) == 0 {
						k1, k2 := string(generateByteslice(16)), string(generateByteslice(16))
						if k2 < k1 {
							k1, k2 = k2, k1
						}
						bpt.FindRange(k1, k2)
					} else {
						k1, v1 := d.RandomKV()
						k2, v2 := d.RandomKV()
						if v1 == nil || v2 == nil {
							return
						}
						if k2 < k1 {
							k1, k2 = k2, k1
						}
						bpt.FindRange(k1, k2)
					}
				})
			}

		}
		wg.Wait()
	}
}

func main() {
	r = rand.New(rand.NewSource(0))
	mu = sync.Mutex{}
	//TestLSMTree()
	Benchmarks()
	// TestBPlusTree()
}
