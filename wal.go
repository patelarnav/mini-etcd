package main

import (
	"bufio"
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
	if err != nil{
		return err
	}
	return wal.file.Sync()
}

func (wal *WAL) Replay(kv *KVStore) error {
	file, err := os.Open(wal.file.Name())
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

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
