package main

import (
	"net"
	"testing"
)

func TestHandlePutRequest(t *testing.T) {
	kv := NewKVStore()
	key := "name"
	value := "arnav"
	response := handlePutRequest(kv, key, value)
	expected := "Put value arnav of key name\n"
	if response != expected {
		t.Errorf("Expected %q Got %q", expected, response)
	}

	val, ok := kv.Get(key)

	if !ok {
		t.Fatal("Expected key not found")
	}

	if val != "arnav" {
		t.Error("Expected value not found")
	}
}

func TestHandlePutRequestWithSpcaes(t *testing.T){
	kv := NewKVStore()
	key := "name"
	value := "arnav patel"
	response := handlePutRequest(kv, key, value)
	expected := "Put value arnav patel of key name\n"
	if response != expected {
		t.Errorf("Expected %q Got %q", expected, response)
	}

	val, ok := kv.Get(key)

	if !ok {
		t.Fatal("Expected key not found")
	}

	if val != "arnav patel" {
		t.Error("Expected value not found")
	}
}

func TestHandleGetRequest(t *testing.T) {
	kv := NewKVStore()
	key := "name"
	value := "sentinel"

	kv.Put(key, value)
	response := handleGetRequest(kv, key)
	expected := "value for key name is sentinel\n"
	if response != expected {
		t.Errorf("Expected %q Got %q", expected, response)
	}

	key = "notname"
	response = handleGetRequest(kv, key)

	expected = "value for key notname does not exist\n"
	if response != expected {
		t.Errorf("Expected %q Got %q", expected, response)
	}
}

func TestHandleDeleteRequest(t *testing.T) {
	kv := NewKVStore()
	key := "name"
	value := "sentinel"
	kv.Put(key, value)

	val, ok := kv.Get(key)

	if !ok {
		t.Fatal("The value for key couldnt be set")
	}

	if val != "sentinel" {
		t.Fatal("Wrong value set for key")
	}

	response := handleDeleteRequest(kv, key)
	expected := "Deleted key name\n"

	if response != expected {
		t.Errorf("Expected %q, got %q", expected, response)
	}

	_, ok = kv.Get(key)

	if ok {
		t.Error("Key didnt get deleted")
	}
}

func TestSendResponse(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	response := "hello\n"
	go sendResponse(serverConn, response)

	buffer := make([]byte, 100)

	n, err := clientConn.Read(buffer)

	if err != nil {
		t.Fatalf("Error reading from connection: %q", err)
	}
	received := string(buffer[:n])

	if received != response {
		t.Errorf("Expected %q, Received %q", response, received)
	}

}

func TestHandleConnction(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	kv := NewKVStore()
	go handleConnection(kv, serverConn)

	_, err := clientConn.Write([]byte("PUT name arnav patel\n"))

	if err != nil {
		t.Fatalf("Error sending request %q", err)
	}

	buffer := make([]byte, 100)

	n, err := clientConn.Read(buffer)

	if err != nil {
		t.Fatalf("Error receiving request %q", err)
	}

	received := string(buffer[:n])
	expected := "Put value arnav patel of key name\n"

	if received != expected {
		t.Errorf("Expected %q, got %q", expected, received)
	}

	value, ok := kv.Get("name")

	if !ok {
		t.Fatal("Expected key to exist after PUT")
	}

	if value != "arnav patel" {
		t.Errorf("Expected value %q, got %q", "arnav patel", value)
	}

}

