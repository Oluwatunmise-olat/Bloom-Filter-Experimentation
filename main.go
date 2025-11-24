package main

import (
	"fmt"
	"hash/fnv"
)

/**
- Benefit of this data structure is for memory efficiency. It answers the question of does this item exists?
- It gives a probabilistic answer for truthy case (Probably, Item may exists) but a certain answer for falsy cases (No, item does not exists)
*/

type BloomFilter struct {
	bitset      []bool
	size        uint32
	numOfHashes int
}

func NewBloomFilter(size uint32, numOfHashes int) *BloomFilter {
	return &BloomFilter{
		bitset:      make([]bool, size),
		size:        size,
		numOfHashes: numOfHashes,
	}
}

func (bf *BloomFilter) getHashPositions(item string) []uint32 {
	positions := make([]uint32, 0, bf.numOfHashes)

	for i := 0; i < bf.numOfHashes; i++ {
		hasher := fnv.New32a()

		hasher.Write([]byte(fmt.Sprintf("%s%d", item, i)))

		hash := hasher.Sum32()

		positions = append(positions, hash%bf.size)
	}

	return positions
}

func (bf *BloomFilter) InsertItem(item string) {
	positions := bf.getHashPositions(item)

	for _, position := range positions {
		bf.bitset[position] = true
	}
}

func (bf *BloomFilter) CheckItemPossiblyExists(item string) bool {
	positions := bf.getHashPositions(item)

	for _, position := range positions {
		if !bf.bitset[position] {
			return false
		}
	}

	return true
}

func main() {
	bf := NewBloomFilter(250, 5)

	bf.InsertItem("_olat.b")
	
	bf.InsertItem("olatb_")

	isUserNameTaken := bf.CheckItemPossiblyExists("_olatb")

	fmt.Printf("%t\n", isUserNameTaken)
}
