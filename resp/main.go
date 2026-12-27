package main

import (
	"fmt"
	"io"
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
	defer l.Close()

	aof, err := NewAof("database.aof")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer aof.Close()
	aof.Read(func(value Value) {
		if len(value.array) == 0 {
			return
		}
		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]
		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("invalid command in Aof", command)
			return
		}
		handler(args)
	})

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}
		go handlerConnection(conn, aof)
	}

}

func handlerConnection(conn net.Conn, aof *Aof) {
	defer conn.Close()
	resp := NewResp(conn)
	writer := NewWriter(conn)

	for {
		val, err := resp.Read()
		if err != nil {
			if err != io.EOF {
				fmt.Println("Read error:", err)
			}
			return
		}

		if val.typ != "array" {
			fmt.Println("Invalid request, expected array")
			continue
		}

		if len(val.array) == 0 {
			fmt.Println("Invalid request, expected array length > 0")
			continue
		}

		command := strings.ToUpper(val.array[0].bulk)
		args := val.array[1:]

		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command:", command)
			writer.Write(Value{typ: "error", str: "ERR unknown command '" + command + "'"})
			continue
		}

		// Выполняем команду
		result := handler(args)

		// Пишем в AOF только успешные команды изменения данных
		if (command == "SET" || command == "HSET") && result.typ != "error" {
			if err := aof.Write(val); err != nil {
				fmt.Println("AOF write error:", err)
			}
		}

		// Отправляем результат клиенту
		if err := writer.Write(result); err != nil {
			fmt.Println("Write error:", err)
			return
		}
	}
}
