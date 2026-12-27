package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	// открыли порт по tcp и слушаем его
	l, err := net.Listen("tcp", ":6380")
	if err != nil {
		fmt.Println(err)
		return
	}
	//далее создаем переменную в которую будем получать запросы от юзеров

	conn, err := l.Accept()
	if err != nil {
		fmt.Printf("Err:%s", err.Error())
		return
	}
	defer conn.Close()

	// далее мы бесконесчно случаем наши запрос
	for {
		respp := NewResp(conn)
		val, err := respp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}

		if val.typ != "array" {
			fmt.Println("Invalid request, expected array")
			continue
		}
		if len(val.array) <= 2 {
			fmt.Println("Invalid request, expected array length > 0")
			continue
		}
		command := strings.ToUpper(val.array[0].bulk)
		arg := val.array[1:]
		writer := NewWriter(conn)
		handl, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			writer.Write(Value{typ: "string", str: ""})
			continue
		}
		result := handl(arg)
		writer.Write(result)

	}

}
