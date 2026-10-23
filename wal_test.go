package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestLogOperation(t *testing.T) {
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}

	op := Operation{
		Type:  PutOperation,
		Key:   "name",
		Value: "arnav patel",
	}
	err = logfile.LogOperation(op)

	if err != nil {
		t.Errorf("Error Writing Log %q", err)
	}

	err = logfile.Close()

	if err != nil {
		t.Errorf("Error closing logfile %q", err)
	}

	contents, err := os.ReadFile(filename)

	if err != nil {
		t.Fatalf("Error reading logfile: %v", err)
	}

	expected := "{\"Type\":0,\"Key\":\"name\",\"Value\":\"arnav patel\"}\n"

	if string(contents) != expected {
		t.Errorf("Expcted %q, got %q", expected, string(contents))
	}

}

func TestWalReplay(t *testing.T) {
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}

	ops := []Operation{
		{Type: PutOperation, Key: "name", Value: "arnav Patel"},
		{Type: PutOperation, Key: "city", Value: "Patna"},
		{Type: DeleteOperation, Key: "name"},
		{Type: PutOperation, Key: "city", Value: "Gurgaon"},
	}

	for _, op := range ops {
		err = logfile.LogOperation(op)
		if err != nil {
			t.Fatalf("Could not apply operation %v, %q", op, err)
		}
	}

	if err := logfile.Close(); err != nil {
		t.Errorf("Error closing logfile: %v", err)
	}

	logfile, err = NewWAL(filename)

	if err != nil {
		t.Fatalf("Could not reinitialise logfile %s, %v", filename, err)
	}

	kv := NewKVStore()
	if err := logfile.Replay(kv); err != nil {
		t.Fatal(err)
	}
	if err := logfile.Close(); err != nil {
		t.Errorf("Error reclosing logfile: %v", err)
	}
	val, ok := kv.Get("city")

	if !ok || val != "Gurgaon" {
		t.Errorf("The city is wrong or does not exist, expected Gurgaon, got %q, exists %v", val, ok)
	}

	val, ok = kv.Get("name")

	if ok {
		t.Errorf("The name shouldnt have existed, got %q", val)
	}

}

func TestMalformedReplay(t *testing.T) {
	filename := t.TempDir() + "/wal.log"
	logfile, err := NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not initialise logfile %s, %v", filename, err)
	}

	ops := []Operation{
		{Type: PutOperation, Key: "name", Value: "arnav Patel"},
		{Type: PutOperation, Key: "city", Value: "Patna"},
		{Type: DeleteOperation, Key: "name"},
	}

	for _, op := range ops {

		record, err := json.Marshal(op)
		if err != nil {
			t.Fatalf("Error converting %v to bytes %v", op, err)
		}
		record = append(record, '\n')
		_, err = logfile.file.Write(record)
		if err != nil {
			t.Fatalf("Error writing %v to logfile %v", op, err)
		}
		if err := logfile.file.Sync(); err != nil {
			t.Fatalf("Error syncing from memory to logfile %v", err)
		}
	}
	op := Operation{
		Type:  PutOperation,
		Key:   "city",
		Value: "Gurgaon",
	}

	record, err := json.Marshal(op)
	if err != nil {
		t.Fatalf("Error converting %v to bytes %v", op, err)
	}
	record = record[:len(record)/2]

	_, err = logfile.file.Write(record)
	if err != nil {
		t.Fatalf("Error writing %v to logfile %v", op, err)
	}

	if err := logfile.file.Sync(); err != nil {
		t.Fatalf("Error syncing from memory to logfile %v", err)
	}

	if err := logfile.Close(); err != nil {
		t.Errorf("Error closing logfile: %v", err)
	}

	logfile, err = NewWAL(filename)

	if err != nil {
		t.Fatalf("Could not reinitialise logfile %s, %v", filename, err)
	}

	kv := NewKVStore()
	if err := logfile.Replay(kv); err != nil {
		t.Fatal(err)
	}
	if err := logfile.Close(); err != nil {
		t.Errorf("Error reclosing logfile: %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Error reading WAL: %v", err)
	}

	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Error("Expected WAL to end with a newline after recovery")
	}
	val, ok := kv.Get("city")

	if !ok || val != "Patna" {
		t.Errorf("The city is wrong or does not exist, expected Patna, got %q, exists %v", val, ok)
	}

	logfile, err = NewWAL(filename)
	if err != nil {
		t.Fatalf("Could not re-initialise logfile %s, %v", filename, err)
	}
	record, err = json.Marshal(op)
	if err != nil {
		t.Fatalf("Error converting %v to bytes %v", op, err)
	}
	record = record[:len(record)/2]

	record = append(record, '\n')
	_, err = logfile.file.Write(record)
	if err != nil {
		t.Fatalf("Error writing %v to logfile %v", op, err)
	}

	if err := logfile.file.Sync(); err != nil {
		t.Fatalf("Error syncing from memory to logfile %v", err)
	}

	if err := logfile.Close(); err != nil {
		t.Errorf("Error closing logfile: %v", err)
	}

	logfile, err = NewWAL(filename)

	if err != nil {
		t.Fatalf("Could not reinitialise logfile %s, %v", filename, err)
	}

	kv = NewKVStore()
	if err := logfile.Replay(kv); err == nil {
		t.Fatal("Expected an error when replaying malformed JSON, got nil")
	}
	if err := logfile.Close(); err != nil {
		t.Errorf("Error closing logfile: %v", err)
	}

}
