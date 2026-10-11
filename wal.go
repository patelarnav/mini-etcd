package main

import (
	"os"
	"encoding/json"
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
	if err != nil{
		return err
	}
	record = append(record, '\n')
	_, err = wal.file.Write(record)
	return err
}

func (wal *WAL) Close() error {
	return wal.file.Close()
}
