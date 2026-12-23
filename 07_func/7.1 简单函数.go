package main

import (
	"fmt"
	"math/rand"
)

// 1 函数定义
// 定义函数 - func
func helloworld() {
	fmt.Println("helloworld")
}

// 定义 1 个参数
func namePrint(name string) {
	fmt.Println(name)
}

// 定义 2 个参数
func studentInfo(sid int, sname string) {
	fmt.Println("学号为:", sid, "；学生姓名为:", sname)
}

// 如果n个参数的类型是相同的，可以只写一个类型
func studentInfo2(sid, sname string) {
	fmt.Println("学号为:", sid, "；学生姓名为:", sname)
}
func studentInfo3(sid, sname, phone, class string) {
	fmt.Println("学号为:", sid, "；学生姓名为:", sname, "；电话为:", phone, "；班级为:", class)
}

// 定义 多 个参数 - ...(切片)
func numPrint(numList ...int) {
	fmt.Println(numList)
	var sum int
	// 知识点：索引, 元素值 := range list，不使用就用 _ 占位
	for _, val := range numList {
		sum += val
	}
	fmt.Println(sum)
}

// 2、返回值
// 无返回值
func test() {
	return
}

// 1 个返回值
func return1() string {
	return " "
}

// 2 个返回值
func return2() (int, string) {
	return 2, "two"
}

// 命名式函数返回
func return3() (name string) {
	name = "aaa"
	return name
}

func return4() (id int, name string) {
	if rand.Int() > 5 {
		name = "猪猪"
		return rand.Int(), name
	} else {
		name = "牛牛"
		return rand.Int(), name
	}
}

func main() {
	// 调用函数
	helloworld()

	// 调用 1 个参数的函数
	namePrint("大牛")

	// 调用 2 个参数的函数
	studentInfo(123, "大牛")
	// 同类型参数，省略写法
	studentInfo2("123", "大牛")
	studentInfo3("1234", "大鸭", "1212211", "401")

	// 调用 多 个参数的函数
	numPrint() // []
	numPrint(1, 2, 3, 4)

	// go函数里面不能再创建命名函数，只能创建匿名函数
	var name = func() string {
		return "牛牛"
	}
	fmt.Println(name)

	var name2 = func() {
		fmt.Println("name2")
	}
	name2()
}
