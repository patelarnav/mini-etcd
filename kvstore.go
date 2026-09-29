package main


type OperationType int

const(
	PutOperation OperationType = iota
	DeleteOperation
)

type Operation struct {
	Type OperationType
	Key string
	Value string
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

