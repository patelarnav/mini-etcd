package main

import (
	"fmt"
	"net"
	"bufio"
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

	for scanner.Scan(){
		request := scanner.Text()
		fmt.Println("received",request)
	}

	if err := scanner.Err(); err != nil{
		panic(err)
	}

}