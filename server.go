package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func sendResponse(conn net.Conn, resp string){
	_, err := conn.Write([] byte(resp))
	if err != nil{
		panic(err)
	}
}

func main(){
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Server is listening on port 8080...")

	kv := NewKVStore()
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("Client connected:", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)


	for scanner.Scan(){
		request := scanner.Text()
		parts := strings.Fields(request)
		if len(parts) < 1{
			response := "Invalid input\n"
			sendResponse(conn,response)
			continue
		}
		switch parts[0]{
		case "PUT":
			if len(parts) < 3{
				response := "Invalid PUT needs a key and a value\n"
				sendResponse(conn,response)
				continue
			}

			op := Operation{
				Type: PutOperation,
				Key: parts[1],
				Value: parts[2],
			}

			kv.ApplyOperation(op)
			response := fmt.Sprintf("Put value %s of key %s\n",parts[2],parts[1])
			sendResponse(conn,response)
		case "DELETE":
			if len(parts) < 2{
				response := "Invalid DELETE needs a key\n"
				sendResponse(conn,response)
				continue
			}
			op := Operation{
				Type: DeleteOperation,
				Key: parts[1],
			}
			kv.ApplyOperation(op)
			response := fmt.Sprintf("Deleted key %s\n",parts[1])
			sendResponse(conn,response)
		case "GET":
			if len(parts) < 2{
				response := "Invalid GET needs a key\n"
				sendResponse(conn,response)
				continue
			}
			val, ok := kv.Get(parts[1])
			if ok{
				response := fmt.Sprintf("value for key %s is %s\n", parts[1],val)
				sendResponse(conn,response)
			} else {
				response := fmt.Sprintf("value for key %s does not exist\n",parts[1])
				sendResponse(conn,response)
			}
		default:
			response := fmt.Sprintf("Unknown request type %s", request)
			sendResponse(conn,response)
		}

	}

	if err := scanner.Err(); err != nil{
		panic(err)
	}

}