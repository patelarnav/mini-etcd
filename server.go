package main

import (
	"fmt"
	"net"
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

	buffer := make([]byte, 1024)
	for{
		n, err := conn.Read(buffer)
		if err != nil {
			panic(err)
		}
		fmt.Println("Read",string(buffer[:n]))
	}

}