package main

import (
	"bufio"
	"io"
	"os"
	"sync"
	"time"
)

type Aof struct{
	file *os.File
	r *bufio.Reader
	mu sync.Mutex
}



func NewAof(path string)(*Aof,error){
	f,err:=os.OpenFile(path,os.O_CREATE,0666)
	if err != nil{
		return nil,err
	}

	aof := &Aof{
		file: f,
		r: bufio.NewReader(f),
	}

	go func() {
		for  {
			aof.mu.Lock()
			aof.file.Sync()
			aof.mu.Unlock()
			time.Sleep(time.Second)
		}
	}()

	return aof,nil
}


func(a *Aof) Close()error{
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.file.Close()
}
func(a *Aof) Write(value Value)error{
	a.mu.Lock()
	defer a.mu.Unlock()
	_,err :=a.file.Write(value.Marshal())
	if err != nil{
		return err
	}
return  nil
}


func (a *Aof) Read(callback func(value Value))error{
	a.mu.Lock()
	defer a.mu.Unlock()
	resp := NewResp(a.file)

	for{
		value,err := resp.Read()
		if err == nil{
			callback(value)
		}
		if err == io.EOF{
			break
		}
		return err
	}

	return nil
}