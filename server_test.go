package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"
)

func TestHandlePutRequest(t *testing.T) {
	kv := NewKVStore()
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}
	defer logfile.Close()
	var writeMu sync.Mutex
	key := "name"
	value := "arnav"
	response, err := handlePutRequest(kv, logfile, key, value, &writeMu)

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
	var writeMu sync.Mutex
	response, err := handlePutRequest(kv, logfile, key, value, &writeMu)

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
	value := "arnav"

	kv.Put(key, value)
	response := handleGetRequest(kv, key)
	expected := "value for key name is arnav\n"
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
	var writeMu sync.Mutex
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}
	defer logfile.Close()
	key := "name"
	value := "arnav patel"
	if _, err := handlePutRequest(kv, logfile, key, value, &writeMu); err != nil {
		t.Fatal(err)
	}

	response, err := handleDeleteRequest(kv, logfile, key, &writeMu)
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
	var writeMu sync.Mutex
	ct := NewConnectionTracker()
	go handleConnection(kv, logfile, serverConn, ct, &writeMu)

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

func TestConcurrentPuts(t *testing.T) {

	kv := NewKVStore()
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %q", filename, err)
	}
	defer logfile.Close()
	var writeMu sync.Mutex

	const numGoRoutines = 100
	var wg sync.WaitGroup
	wg.Add(numGoRoutines)

	for i := range numGoRoutines {
		go func(i int) {
			defer wg.Done()

			n := i / 10
			key := fmt.Sprintf("key-%d", n)
			value := fmt.Sprintf("value-%d", i)
			response, err := handlePutRequest(kv, logfile, key, value, &writeMu)
			if err != nil {
				t.Errorf("Sequence %d,Error saving PUT operation, %q", i, err)
			}

			expected := fmt.Sprintf("Put value value-%d of key key-%d\n", i, n)
			if response != expected {
				t.Errorf("Expected %q Got %q", expected, response)
			}

		}(i)
	}
	wg.Wait()

	testKV := NewKVStore()

	if err = logfile.Replay(testKV); err != nil {
		t.Fatalf("Failed to replay logs on New map, %q", err)
	}

	noKeys := numGoRoutines / 10
	for i := range noKeys {
		key := fmt.Sprintf("key-%d", i)
		value, exists := kv.Get(key)

		if !exists {
			t.Errorf("Value for key %q doesnt exist in the original store, should exist.", key)
			continue
		}
		testValue, ok := testKV.Get(key)

		if !ok {
			t.Errorf("Value for key %q not found, should exist", key)
			continue
		}

		if value != testValue {
			t.Errorf("Incorrect value for key %q, got %q, expected %q", key, testValue, value)
		}
	}

	fmt.Println("Conc Server test finished")
}

func TestShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- serve(ctx, listener, t.TempDir()+"/wal.log")
	}()

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not stop after cancellation")
	}
}

func TestShutdownWithActiveConnection(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	filename := t.TempDir() + "/wal.log"
	go func() {
		done <- serve(ctx, listener, filename)
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("Error making connection, %q", err)
	}
	defer conn.Close()

	if _, err := conn.Write([]byte("PUT name arnav\n")); err != nil {
		t.Fatalf("Error sending request: %v", err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}

	response, err := bufio.NewReader(conn).ReadString('\n')

	if err != nil {
		t.Fatalf("Error reading response: %v", err)
	}

	if response != "Put value arnav of key name\n" {
		t.Fatalf("Unexpected response; %q", response)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not stop after cancellation")
	}
}
