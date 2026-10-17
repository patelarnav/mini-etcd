package main

import (
	"net"
	"testing"
)

func TestHandlePutRequest(t *testing.T) {
	kv := NewKVStore()
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}
	defer logfile.Close()
	key := "name"
	value := "arnav"
	response, err := handlePutRequest(kv, logfile, key, value)

	if err != nil {
		t.Fatalf("Error saving PUT operation, %q", err)
	}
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

func TestHandlePutRequestWithSpcaes(t *testing.T) {
	kv := NewKVStore()
	key := "name"
	value := "arnav patel"
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}
	defer logfile.Close()
	response, err := handlePutRequest(kv, logfile, key, value)

	if err != nil {
		t.Fatalf("Error saving PUT operation: %v", err)
	}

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
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}
	defer logfile.Close()
	key := "name"
	value := "arnav patel"
	if _, err := handlePutRequest(kv, logfile, key, value); err != nil {
		t.Fatal(err)
	}

	response, err := handleDeleteRequest(kv, logfile, key)
	if err != nil {
		t.Fatalf("Error saving DELETE operation: %v", err)
	}

	expected := "Deleted key name\n"

	if response != expected {
		t.Errorf("Expected %q, got %q", expected, response)
	}

	_, ok := kv.Get(key)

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

func TestHandleConnection(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	kv := NewKVStore()

	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}
	defer logfile.Close()
	go handleConnection(kv, logfile, serverConn)

	_, err = clientConn.Write([]byte("PUT name arnav patel\n"))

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
