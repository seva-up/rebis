package main

import (
	"fmt"
	"net"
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
		//тут мы типо пишим ответ клинту через метод врайт отвечат просто ок
		_ = val
		writer := NewWriter(conn)
		err = writer.Write(Value{typ: "string", str: "OK"})
		if err != nil {
			return
		}
	}

}
