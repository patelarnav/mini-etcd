package main

import (
	"fmt"
)

type OperationType int

const(
	PutOperation OperationType = iota
	GetOperation
	DeleteOperation
)

type Operation struct {
	Type OperationType
	Key string
	Value string
}

func NewOperation(opType OperationType, key string, value string) *Operation {
	return &Operation{
		Type: opType,
		Key: key,
		Value: value,
	}
}

type KVStore struct {
	store map[string]string
}

func NewKVStore() *KVStore {
	return &KVStore{
		store: make(map[string]string),
	}
}

func (kv *KVStore) ApplyOperation(op Operation){
	switch op.Type {
	case PutOperation:
		kv.Put(op.Key, op.Value)
	case GetOperation:
		value, ok := kv.Get(op.Key)
		if ok{
			fmt.Println(value)
		}else{
			fmt.Println("key does not exist")
		}
	case DeleteOperation:
		kv.Delete(op.Key)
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
	op := NewOperation(PutOperation, "name", "arnav")

	kv.ApplyOperation(*op)

	op = NewOperation(GetOperation, "name", "")
	kv.ApplyOperation(*op)
	op = NewOperation(DeleteOperation, "name", "")
	kv.ApplyOperation(*op)
	op = NewOperation(GetOperation, "name", "")
	kv.ApplyOperation(*op)
	kv.Put("name", "arnav")

}