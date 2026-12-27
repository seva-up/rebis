package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	input := "$5\r\nAdmin\r\n"
	reader := bufio.NewReader(strings.NewReader(input))

	b, _ := reader.ReadByte() // $ // "5\r\nAdmin\r\n"

	if b != '$' {
		fmt.Println("Invalid type, expecting bulk strings only")
		os.Exit(1)
	}

	size, _ := reader.ReadByte() // 5 // "\r\nAdmin\r\n"

	sizeInt, _ := strconv.ParseInt(string(size), 10, 64) // получили что это 5

	reader.ReadByte() //\r // "\nAdmin\r\n"
	reader.ReadByte() //\n // "Admin\r\n"

	name := make([]byte, sizeInt) //здесь создаем слайс байтов куда запишем значение

	reader.Read(name)

	fmt.Println(string(name))

}
