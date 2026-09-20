package main

import (
	"fmt"
)

type KVStore struct {
	store map[string]string
}

func NewKVStore() *KVStore {
	return &KVStore{
		store: make(map[string]string),
	}
}

func (kv *KVStore) Put(key string, value string) {
	kv.store[key] = value
}

func (kv *KVStore) Get(key string) (string, bool) {
	value, ok := kv.store[key]
	return value, ok
}

func (kv *KVStore) Delete(key string) {
	delete(kv.store, key)
}

func main() {
	kv := NewKVStore()

	kv.Put("name", "arnav")

	value, ok := kv.Get("name")
	if ok {
		fmt.Println(value)
	}

	kv.Delete("name")

	_, ok = kv.Get("name")
	if !ok {
		fmt.Println("key does not exist")
	}
}