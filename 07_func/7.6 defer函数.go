package main

import "fmt"

func main() {

	// defer只能拿到在defer之前申明的变量
	var name string

	defer fmt.Println("world")
	defer fmt.Println("hello")
	defer func() {
		fmt.Println("defer2")
	}()
	defer func() {
		fmt.Println("defer1")
	}()
	defer func() {
		name = "大牛"
		fmt.Println("name:", name)
	}()
	return
}
