package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func main(){
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Server is listening on port 8080...")

	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("Client connected:", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)

	kv := NewKVStore()
	for scanner.Scan(){
		request := scanner.Text()
		parts := strings.Fields(request)
		if len(parts) < 1{
			fmt.Println("Invalid input")
			continue
		}
		switch parts[0]{
		case "PUT":
			if len(parts) < 3{
				fmt.Println("Invalid PUT needs a key and a value")
				continue
			}

			op := Operation{
				Type: PutOperation,
				Key: parts[1],
				Value: parts[2],
			}

			kv.ApplyOperation(op)
		case "DELETE":
			if len(parts) < 2{
				fmt.Println("Invalid DELETE needs a key")
				continue
			}
			op := Operation{
				Type: DeleteOperation,
				Key: parts[1],
			}

			kv.ApplyOperation(op)
		case "GET":
			if len(parts) < 2{
				fmt.Println("Invalid GET needs a key")
				continue
			}
			val, ok := kv.Get(parts[1])
			if ok{
				fmt.Println("value for key",parts[1],"is",val)
			} else {
				fmt.Println("The value for",parts[1],"does not exist")
			}
		default:
			fmt.Println("Unknown request type\n", parts)
		}

	}

	if err := scanner.Err(); err != nil{
		panic(err)
	}

}