package main

import (
	"testing"
)

func TestBloomFilter_HappyPath(t *testing.T) {
	bf := NewBloomFilter(100, 3)

	item := "my_username"
	
	if bf.CheckItemPossiblyExists(item) {
		t.Errorf("Expected %s not to exist", item)
	}


	bf.InsertItem(item)

	if !bf.CheckItemPossiblyExists(item) {
		t.Fatalf("Item was inserted but bloom filter returned false")
	}
}

// If an item was inserted, it should always be seen as added
func TestBloomFilter_NoFalseNegative(t *testing.T) {
	bf := NewBloomFilter(1000, 5)

	items := []string{"olt.b", "_olatb", "olatb", "olatb_"}

	for _, value := range items {
		bf.InsertItem(value)
	}

	for _, item := range items {
		if !bf.CheckItemPossiblyExists(item) {
			t.Errorf("False negative detected found (%s).", item)
		}
	}
}