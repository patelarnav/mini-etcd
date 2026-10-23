package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
)

type WAL struct {
	file *os.File
}

func NewWAL(filename string) (*WAL, error) {
	file, err := os.OpenFile(
		filename,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)

	if err != nil {
		return nil, err
	}

	return &WAL{
		file: file,
	}, nil
}

func (wal *WAL) LogOperation(op Operation) error {
	record, err := json.Marshal(op)
	if err != nil {
		return err
	}
	record = append(record, '\n')
	_, err = wal.file.Write(record)
	if err != nil {
		return err
	}
	return wal.file.Sync()
}

func (wal *WAL) Replay(kv *KVStore) error {
	data, err := os.ReadFile(wal.file.Name())
	if err != nil {
		return err
	}
	lastNewLine := bytes.LastIndexByte(data, '\n')
	validLen := lastNewLine + 1

	if validLen < len(data) {
		if err := wal.file.Truncate(int64(validLen)); err != nil {
			return err
		}

		if err := wal.file.Sync(); err != nil {
			return err
		}
	}

	scanner := bufio.NewScanner(bytes.NewReader(data[:validLen]))

	for scanner.Scan() {
		var op Operation

		err := json.Unmarshal(scanner.Bytes(), &op)
		if err != nil {
			return err
		}

		kv.ApplyOperation(op)
	}

	return scanner.Err()
}

func (wal *WAL) Close() error {
	return wal.file.Close()
}
