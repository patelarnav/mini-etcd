package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

func sendResponse(conn net.Conn, resp string) {
	_, err := conn.Write([]byte(resp))
	if err != nil {
		panic(err)
	}
}

func handlePutRequest(kv *KVStore, wal *WAL, key string, value string, writeMu *sync.Mutex) (string, error) {
	op := Operation{
		Type:  PutOperation,
		Key:   key,
		Value: value,
	}

	writeMu.Lock()
	defer writeMu.Unlock()
	if err := wal.LogOperation(op); err != nil {
		return "", err
	}
	kv.ApplyOperation(op)
	response := fmt.Sprintf("Put value %s of key %s\n", op.Value, op.Key)
	return response, nil
}

func handleDeleteRequest(kv *KVStore, wal *WAL, key string, writeMu *sync.Mutex) (string, error) {
	op := Operation{
		Type: DeleteOperation,
		Key:  key,
	}

	writeMu.Lock()
	defer writeMu.Unlock()
	if err := wal.LogOperation(op); err != nil {
		return "", err
	}

	kv.ApplyOperation(op)
	response := fmt.Sprintf("Deleted key %s\n", op.Key)
	return response, nil
}

func handleGetRequest(kv *KVStore, key string) string {
	var response string
	val, ok := kv.Get(key)
	if ok {
		response = fmt.Sprintf("value for key %s is %s\n", key, val)
	} else {
		response = fmt.Sprintf("value for key %s does not exist\n", key)
	}
	return response
}

func handleConnection(kv *KVStore, wal *WAL, conn net.Conn, writeMu *sync.Mutex) {
	defer conn.Close()
	fmt.Println("Client connected:", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		request := scanner.Text()
		parts := strings.Fields(request)
		if len(parts) < 1 {
			response := "Invalid input\n"
			sendResponse(conn, response)
			continue
		}
		switch parts[0] {
		case "PUT":
			if len(parts) < 3 {
				response := "Invalid PUT needs a key and a value\n"
				sendResponse(conn, response)
				continue
			}
			key := parts[1]
			value := strings.Join(parts[2:], " ")
			response, err := handlePutRequest(kv, wal, key, value, writeMu)
			if err != nil {
				sendResponse(conn, "Error saving PUT operation\n")
				continue
			}
			sendResponse(conn, response)

		case "DELETE":
			if len(parts) < 2 {
				response := "Invalid DELETE needs a key\n"
				sendResponse(conn, response)
				continue
			}
			key := parts[1]
			response, err := handleDeleteRequest(kv, wal, key, writeMu)
			if err != nil {
				sendResponse(conn, "Error saving DELETE operation\n")
				continue
			}
			sendResponse(conn, response)
		case "GET":
			if len(parts) < 2 {
				response := "Invalid GET needs a key\n"
				sendResponse(conn, response)
				continue
			}
			sendResponse(conn, handleGetRequest(kv, parts[1]))
		default:
			response := fmt.Sprintf("Unknown request type %s\n", request)
			sendResponse(conn, response)
		}

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading from connection:", err)
	}

}

func server() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Server is listening on port 8080...")

	kv := NewKVStore()

	wal, err := NewWAL("wal.log")

	if err != nil {
		panic(err)
	}

	defer wal.Close()

	if err := wal.Replay(kv); err != nil {
		panic(err)
	}

	var writeMu sync.Mutex
	for {
		conn, err := listener.Accept()
		if err != nil {
			panic(err)
		}

		go handleConnection(kv, wal, conn, &writeMu)
	}

}
