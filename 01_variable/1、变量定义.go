package main

import (
	"fmt"
	"goStudyProject/01_variable/kuabao"
)

// 定义一个函数
func age() {
	fmt.Print(12)
}

var height = 10

var (
	c1 = "ccc"
	c2 = "cc"
)

// 常量
const d = "ddd"

func main() {
	// 先声明，再赋值
	var dog1 string
	dog1 = "福福"
	fmt.Println(dog1)

	// 直接声明和赋值一起
	var dog2 string = "福福"
	fmt.Println(dog2)

	var dog3 = "福福"
	fmt.Println(dog3)

	// 短声明 :=
	dog4 := "福福"
	fmt.Println(dog4)

	age()

	fmt.Println(height)

	var a1, a2 = 1, 2
	fmt.Println(a1, a2)

	var b1, b2 = 1, "福福"
	fmt.Println(b1, b2)

	// 跨包访问：首字母大写的变量、函数。方法，属性可在包外进行访问
	fmt.Println(kuabao.Car)

}
