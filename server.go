package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
)

type connectionTracker struct {
	mu      sync.Mutex
	conns   map[net.Conn]struct{}
	closing bool
}

func NewConnectionTracker() *connectionTracker {
	return &connectionTracker{
		conns: make(map[net.Conn]struct{}),
	}
}

func (ct *connectionTracker) Add(conn net.Conn) bool {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if ct.closing {
		conn.Close()
		return false
	}

	ct.conns[conn] = struct{}{}
	return true
}

func (ct *connectionTracker) Remove(conn net.Conn) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	delete(ct.conns, conn)
}

func (ct *connectionTracker) closeAll() {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	ct.closing = true
	for conn := range ct.conns {
		conn.Close()
		delete(ct.conns, conn)
	}
}

func sendResponse(conn net.Conn, resp string) error {
	_, err := conn.Write([]byte(resp))
	return err
}

func handlePutRequest(kv *KVStore, wal *WAL, key, value string, writeMu *sync.Mutex) (string, error) {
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
	return fmt.Sprintf("Put value %s of key %s\n", op.Value, op.Key), nil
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
	return fmt.Sprintf("Deleted key %s\n", op.Key), nil
}

func handleGetRequest(kv *KVStore, key string) string {
	val, ok := kv.Get(key)
	if ok {
		return fmt.Sprintf("value for key %s is %s\n", key, val)
	}
	return fmt.Sprintf("value for key %s does not exist\n", key)
}

func handleConnection(
	kv *KVStore,
	wal *WAL,
	conn net.Conn,
	ct *connectionTracker,
	writeMu *sync.Mutex,
) {
	defer func() {
		ct.Remove(conn)
		conn.Close()
	}()

	fmt.Println("Client connected:", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		request := scanner.Text()
		parts := strings.Fields(request)

		if len(parts) < 1 {
			if err := sendResponse(conn, "Invalid input\n"); err != nil {
				fmt.Println("Error writing to client:", err)
				return
			}
			continue
		}

		switch parts[0] {
		case "PUT":
			if len(parts) < 3 {
				if err := sendResponse(conn, "Invalid PUT needs a key and a value\n"); err != nil {
					fmt.Println("Error writing to client:", err)
					return
				}
				continue
			}

			key := parts[1]
			value := strings.Join(parts[2:], " ")

			response, err := handlePutRequest(kv, wal, key, value, writeMu)
			if err != nil {
				if writeErr := sendResponse(conn, "Error saving PUT operation\n"); writeErr != nil {
					fmt.Println("Error writing to client:", writeErr)
					return
				}
				continue
			}

			if err := sendResponse(conn, response); err != nil {
				fmt.Println("Error writing to client:", err)
				return
			}

		case "DELETE":
			if len(parts) < 2 {
				if err := sendResponse(conn, "Invalid DELETE needs a key\n"); err != nil {
					fmt.Println("Error writing to client:", err)
					return
				}
				continue
			}

			response, err := handleDeleteRequest(kv, wal, parts[1], writeMu)
			if err != nil {
				if writeErr := sendResponse(conn, "Error saving DELETE operation\n"); writeErr != nil {
					fmt.Println("Error writing to client:", writeErr)
					return
				}
				continue
			}

			if err := sendResponse(conn, response); err != nil {
				fmt.Println("Error writing to client:", err)
				return
			}

		case "GET":
			if len(parts) < 2 {
				if err := sendResponse(conn, "Invalid GET needs a key\n"); err != nil {
					fmt.Println("Error writing to client:", err)
					return
				}
				continue
			}

			if err := sendResponse(conn, handleGetRequest(kv, parts[1])); err != nil {
				fmt.Println("Error writing to client:", err)
				return
			}

		default:
			response := fmt.Sprintf("Unknown request type %s\n", request)
			if err := sendResponse(conn, response); err != nil {
				fmt.Println("Error writing to client:", err)
				return
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading from connection:", err)
	}
}

func serve(ctx context.Context, listener net.Listener, filename string) error {
	serveDone := make(chan struct{})
	defer close(serveDone)
	defer listener.Close()

	ct := NewConnectionTracker()

	go func() {
		select {
		case <-ctx.Done():
			listener.Close()
			ct.closeAll()
		case <-serveDone:
			return
		}
	}()

	kv := NewKVStore()

	wal, err := NewWAL(filename)
	if err != nil {
		return err
	}
	defer wal.Close()

	if err := wal.Replay(kv); err != nil {
		return err
	}

	var writeMu sync.Mutex
	var handlers sync.WaitGroup

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break
			}

			ct.closeAll()
			handlers.Wait()
			return err
		}

		if !ct.Add(conn) {
			continue
		}

		handlers.Go(func() {
			handleConnection(kv, wal, conn, ct, &writeMu)
		})
	}

	ct.closeAll()
	handlers.Wait()
	return nil
}
