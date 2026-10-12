package main

import (
	"fmt"
	"log"
	"net/rpc"

	"github.com/joefazee/networking/internal/mathsvc"
)

func main() {

	client, err := rpc.Dial("tcp", "127.0.0.1:9002")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	var result int64
	if err := client.Call("Math.Add", mathsvc.Operands{A: 10, B: 30}, &result); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Math.Add:", result)
}
