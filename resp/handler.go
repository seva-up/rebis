package main

import "sync"

var Handlers = map[string]func([]Value) Value{
	"PING": ping,
	"SET":  set,
	"GET":  get,
	"HSET": hSet,
	"HGET": hGet,
}

func ping(arg []Value) Value {

	if len(arg) == 0 {
		return Value{typ: "string", str: "PONG"}
	}

	return Value{typ: "string", str: arg[0].bulk}
}

var Set = map[string]string{}
var rmu = &sync.RWMutex{}

func set(args []Value) Value {
	if len(args) != 2 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'set' command"}
	}
	key := args[0].bulk
	value := args[1].bulk
	rmu.Lock()
	Set[key] = value
	rmu.Unlock()

	return Value{typ: "string", str: "OK"}
}
func get(args []Value) Value {
	if len(args) != 1 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'get' command"}
	}

	key := args[0].bulk

	rmu.RLock()
	val, ok := Set[key]
	rmu.RUnlock()
	if !ok {
		return Value{typ: "null"}
	}
	return Value{typ: "bulk", bulk: val}
}

var HSet = map[string]map[string]string{}
var hrmu = &sync.RWMutex{}

func hSet(args []Value) Value {
	if len(args) != 3 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'set' command"}
	}
	hash := args[0].bulk
	key := args[1].bulk
	value := args[2].bulk

	hrmu.Lock()
	if _, ok := HSet[hash]; !ok {
		HSet[hash] = map[string]string{}
	}
	HSet[hash][key] = value
	hrmu.Unlock()

	return Value{typ: "string", str: "OK"}
}
func hGet(args []Value) Value {
	if len(args) != 3 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'set' command"}
	}

	hash := args[0].bulk
	key := args[1].bulk
	rmu.RLock()
	val, ok := HSet[hash][key]
	rmu.RUnlock()
	if !ok {
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: val}
}
