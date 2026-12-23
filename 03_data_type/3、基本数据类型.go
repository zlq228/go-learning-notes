package main

import (
	"fmt"
	"math"
)

// 整数型
// 无符号整型
var n1 uint8 = 2
var n2 uint16 = 2
var n3 uint32 = 2
var n4 uint64 = 2
var n5 uint = 2

// 有符号整型
var n6 int8 = 2
var n7 int16 = 2
var n8 int32 = 2
var n9 int64 = 2
var n10 int = 2

func main() {
	// 整数型
	fmt.Printf("%.0f\n", math.Pow(2, 63))
	var n1 int = 9223372036854775807
	fmt.Println(n1)
	//var n2 int = 9223372036854775808 // 会报错
	//fmt.Println(n2)

	// 浮点型 - float32 和 float64
	var f1 float32 = 3.14159265358979323846
	fmt.Println(f1)
	var f2 float64 = 3.14159265358979323846
	fmt.Println(f2)

	// 字符类型
	var c1 = 'a'
	var c2 = 97
	fmt.Println(c1) // 97，直接打印都是数字
	fmt.Println(c2) // 97

	fmt.Printf("%c %c\n", c1, c2) // a a,以字符的格式打印

	var zhong rune = '中'
	fmt.Printf("%c\n", zhong)

	// 字符串
	var s string = "大牛知道"
	fmt.Println(s)

	fmt.Println("大牛\t知道")              // 制表符
	fmt.Println("大牛\n知道")              // 回车
	fmt.Println("\"大牛\"知道")            // 双引号
	fmt.Println("大牛\r知道")              // 回到行首
	fmt.Println("C:\\pprof\\main.exe") // 反斜杠

	// 多行字符串
	var ss = `大牛
大猪
大羊
`
	fmt.Println(ss)

	// 布尔类型
	var state1 bool
	fmt.Println(state1) // 不赋值默认为false

	var state2 bool = false
	fmt.Println(state2)

	var state3 bool = true
	fmt.Println(state3)

	// go的零值逻辑
	var a1 int
	var a2 float32
	var a3 string
	var a4 bool

	fmt.Printf("%#v\n", a1) // 0
	fmt.Printf("%#v\n", a2) // 0
	fmt.Printf("%#v\n", a3) // ""
	fmt.Printf("%#v\n", a4) // false
}
