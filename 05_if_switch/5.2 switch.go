package main

import "fmt"

func main() {
	var day string
	fmt.Printf("请输入星期：")
	fmt.Scan(&day)
	switch day {
	case "周一", "周二", "周三", "周四", "周五":
		fmt.Println("工作日")
	case "周六", "周日":
		fmt.Println("周末")
	default:
		fmt.Println("无效输入")
	}

	// 无表达式 switc
	var score int
	fmt.Printf("请输入学生的成绩：")
	fmt.Scanln(&score)
	switch {
	case score >= 90:
		fmt.Println("优秀")
	case score >= 60:
		fmt.Println("及格")
	default:
		fmt.Println("不及格")
	}

	// 带初始化语句的 switch
	// 在 switch 后先定义临时变量，用分号 ; 隔开，作用域仅限当前 switch 块内
	switch num := 3; num {
	case 1, 2:
		fmt.Println("1或2")
	case 3:
		fmt.Println("3")
	}

	// fallthrough（强制穿透，很少用）
	// fallthrough 无条件进入下一个 case，哪怕下一个 case 条件不满足也会执行
	n := 1
	switch n {
	case 1:
		fmt.Println("执行 1")
		fallthrough
	case 2:
		fmt.Println("也会执行 2") // 注意：fallthrough 会跳过 case 2 的条件检查，直接执行
	case 3:
		fmt.Println("不会执行 3")
	}
}
