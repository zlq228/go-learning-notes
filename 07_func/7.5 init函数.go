package main

import "fmt"

var db int

func init() {
	db = 100
	fmt.Println("init-1")
}

func init() {
	fmt.Println("init-2")
}

func init() {
	fmt.Println("init-3")
}

func main() {
	fmt.Println("main")
	fmt.Println("db:", db)
}
