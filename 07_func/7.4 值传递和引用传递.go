package main

import "fmt"

/*
*
值传递和引用传递

重点：&是取地址，*是解引用
*/

// 值传递
func add(num int) {
	fmt.Println(num)                 // 打印的值是一样的
	fmt.Println("函数里的：", "%p", &num) // 地址不一样
}

// 引用传递
func add2(num *int) {
	fmt.Println("函数里的：", num) // 这里打印的是地址,地址和num2一样
	*num++                    // 函数内的修改会影响外面的num

}

func main() {

	// Go这块的感觉更像 C，大家也知道 Java 它是值传递，Go 能做值传递，也可以做引用传递。
	// 值传递
	var num = 2
	fmt.Println("外面的：", "%p", &num)
	add(num)

	fmt.Println("__________________")

	// 引用传递
	var num2 = 2
	fmt.Println("外面的：", "%p", &num2)
	fmt.Println("引用传递前：", num2)
	add2(&num2)
	fmt.Println("引用传递后：", num2)

}
