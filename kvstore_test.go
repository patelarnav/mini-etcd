package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestPutandGet(t *testing.T) {
	kv := NewKVStore()

	kv.Put("name", "arnav")

	value, ok := kv.Get("name")

	if !ok {
		t.Fatal("Expected key not found")
	}

	if value != "arnav" {
		t.Error("Expected value not found")
	}
}

func TestDelete(t *testing.T) {
	kv := NewKVStore()

	kv.Put("name", "arnav")
	value, ok := kv.Get("name")

	if !ok {
		t.Fatal("Expected key not found")
	}

	if value != "arnav" {
		t.Error("Expected value not found")
	}

	kv.Delete("name")

	_, ok = kv.Get("name")

	if ok {
		t.Error("Expected key to be deleted")
	}
}

func TestApplyOperation(t *testing.T) {
	kv := NewKVStore()

	op := Operation{
		Type:  PutOperation,
		Key:   "name",
		Value: "arnav",
	}

	kv.ApplyOperation(op)

	value, ok := kv.Get("name")

	if !ok {
		t.Fatal("Expected key not found")
	}

	if value != "arnav" {
		t.Error("Expected value not found")
	}

	op = Operation{
		Type: DeleteOperation,
		Key:  "name",
	}

	kv.ApplyOperation(op)

	_, ok = kv.Get("name")

	if ok {
		t.Error("Expected key to be deleted")
	}
}

func TestUpdate(t *testing.T) {
	kv := NewKVStore()

	op := Operation{
		Type:  PutOperation,
		Key:   "name",
		Value: "arnav",
	}
	kv.ApplyOperation(op)

	op = Operation{
		Type:  PutOperation,
		Key:   "name",
		Value: "john",
	}
	kv.ApplyOperation(op)

	value, ok := kv.Get("name")

	if !ok {
		t.Fatal("Expected key not found")
	}

	if value == "arnav" {
		t.Fatal("Value not updated")
	}

	if value != "john" {
		t.Error("Unexpected value updated")
	}
}

func TestGetNonExistentKey(t *testing.T) {
	kv := NewKVStore()

	_, ok := kv.Get("nonexistent")

	if ok {
		t.Error("Expected key to not exist")
	}
}

func TestConcurrencyKVStore(t *testing.T) {
	kv := NewKVStore()
	const numGoRoutines = 100
	var wg sync.WaitGroup
	wg.Add(numGoRoutines)

	for i := 0; i < numGoRoutines; i++ {
		go func(i int) {
			defer wg.Done()

			key := fmt.Sprintf("key-%d", i)
			value := fmt.Sprintf("value-%d", i)

			kv.Put(key, value)

			got, ok := kv.Get(key)

			if !ok {
				t.Errorf("Expected key %q to exist", key)
				return
			} else if got != value {
				t.Errorf("Expected %q, got %q", value, got)
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("Conc test finished")

}
