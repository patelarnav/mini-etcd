package main

import(
	"testing"
) 

func TestHandlePutRequest(t *testing.T){
	kv := NewKVStore()
	key := "name"
	value := "sentinel"
	response := handlePutRequest(kv, key, value)

	if response != "Put value sentinel of key name\n"{
		t.Error("Expected value not updated for key\n")
	}

	val, ok := kv.Get(key)

	if !ok {
		t.Fatal("Expected key not found")
	}

	if val != "sentinel" {
		t.Error("Expected value not found")
	}
}

func TestHandleGetRequest(t *testing.T){
	kv := NewKVStore()
	key := "name"
	value := "sentinel"

	kv.Put(key,value)
	response := handleGetRequest(kv,key)

	if response != "value for key name is sentinel\n"{
		t.Error("Expected response not generated for known key\n")
	}

	key = "notname"
	response = handleGetRequest(kv,key)

	if response != "value for key notname does not exist\n"{
		t.Error("Expected response not generated for unknown key\n")
	}
}

func TestHandleDeleteRequest(t *testing.T){
	kv := NewKVStore()
	key := "name"
	value := "sentinel"
	kv.Put(key,value)

	val, ok := kv.Get(key)

	if !ok {
		t.Fatal("The value for key couldnt be set")
	}

	if val != "sentinel" {
		t.Fatal("Wrong value set for key")
	}

	response := handleDeleteRequest(kv,key)
	if response != "Deleted key name\n"{
		t.Error("Expected respons not generated for deleted key\n")
	}

	_, ok = kv.Get(key)
	
	if ok {
		t.Error("Key didnt get deleted\n")
	}
}