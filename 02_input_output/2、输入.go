package main

import "fmt"

func main() {
	fmt.Println("你好，请输入名字：")
	var name string
	fmt.Scan(&name)
	fmt.Println("输出结果：" + name)

	fmt.Println("你好，请输入年龄：")
	var age int
	n, err := fmt.Scan(&age)
	fmt.Println("输出结果：", n, err, age)

}
