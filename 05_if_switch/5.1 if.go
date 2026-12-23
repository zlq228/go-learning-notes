package main

import "fmt"

/*
*
题目：学生成绩判断

	优秀：90分及以上
	良好：80-89分
	及格：60分及以上
	不及格：60分以下
*/
var score int

func main() {

	fmt.Printf("请输入学生的成绩：")
	fmt.Scanln(&score)
	//fmt.Println(score)

	// Go 和 Java 不同：在if后写判断条件时，Go不要括号，Java要
	// 注意：（1）左大括号 { 不能另起一行，else 必须紧跟在前一个 } 后面，不然编译报错；（2）条件必须为bool
	// 多条件符号和Java相同：&&（与）、 ||（或）、 !（非）

	// 写法一：
	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 80 && score < 90 {
		fmt.Println("良好")
	} else if score >= 60 {
		fmt.Println("及格")
	} else if score < 60 {
		fmt.Println("不及格")
	}

	// 写法二：带初始化语句的 if (if 后面可以先执行一条短语句，用分号 ; 隔开后再写判断条件)
	// 最常用于 查 map 和 处理错误 err
	// 注意：初始化语句里定义的变量（如 val、ok、err），作用域仅限于这个 if / else if / else 链内部
	// (1) 查 map
	var age = map[string]int{
		"妈妈": 60,
		"爸爸": 60,
		"奶奶": 80,
	}
	//fmt.Println(age)
	if val, ok := age["妹妹"]; ok {
		fmt.Println(val)
	} else {
		fmt.Println("该家庭成员不存在")
	}

	//// (2) 处理函数返回的错误
	//if err := saveFile(); err != nil {
	//	fmt.Println("保存失败:", err)
	//	return
	//}

	// 注意：Go 没有三元运算符（不支持 x > 0 ? "正" : "负"），直接用普通 if ... else ... 写
}
