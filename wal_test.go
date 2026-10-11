package main

import (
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
