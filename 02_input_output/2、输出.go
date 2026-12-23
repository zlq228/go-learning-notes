package main

import "fmt"

func main() {
	// 换行打印
	fmt.Println("hello", "你好")
	fmt.Println("您好", "福福")

	// 格式化输出，占位符
	// %s - 打印字符串
	fmt.Printf("%s 你好\n", "大牛") // 需要自己写换行符
	fmt.Print("你好你好")

	// %v - 打印任何值
	fmt.Printf("%v\n", "你好")

	// %T - 打印类型
	fmt.Printf("%v %T %T\n", "大牛", "牛牛", 3.154)

	// %d - 打印整数
	fmt.Printf("%d\n", 3)

	// %.af - 打印保留a位小数（四舍五入）
	fmt.Printf("%f\n", 1.253456788990)
	fmt.Printf("%.2f\n", 1.258887)

	// %#v - 打印 Go 语法形式的值
	fmt.Printf("%#v\n", "")
	fmt.Printf("%#v\n", "你好")
	fmt.Printf("%#v\n", 0.1)
	fmt.Printf("%#v\n", 1)

	// 将格式化之后的内容赋值给一个变量
	name1 := fmt.Sprint("大羊")
	name2 := fmt.Sprintf("%s", "大牛")
	fmt.Println(name1, name2)

}
