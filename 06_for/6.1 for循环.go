package main

import "fmt"

func main() {
	// for循环格式：for 初始化;条件;操作{}
	// 和Java的区别：Go少个括号

	// for循环的几种写法
	// 写法一：标准三段式（初始化; 条件; 后置语句）
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// 求1+2+...+100的和
	var sum int = 0
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Println(sum)

	// 方法二：当 while 用（只留条件）
	var n = 5
	for n > 0 {
		fmt.Println(n)
		n--
	}

	// 方法三：死循环（什么都不写，配合 break / return 退出）
	count := 0
	for {
		count++
		if count == 3 {
			fmt.Println("count=3,跳出循环")
			break // 跳出循环
		}
	}

	// 方法四：for range 遍历（常用）
	list := []string{"a", "b", "c"}
	for i, v := range list {
		fmt.Println(i, v)
	}

	// Go 1.22+ 还支持直接 range 整数（等价于 i := 0; i < 5; i++）
	for i := range 5 {
		fmt.Println(i) // 0 1 2 3 4
	}

	// for range 的用法
	fruits := []string{"苹果", "香蕉", "橘子"}
	// 套路 1：下标和值都要
	for i, v := range fruits {
		fmt.Println(i, v)
	}

	// 套路 2：只要下标（直接不写第二个变量）
	for i := range fruits {
		fmt.Println(i) // 输出：0、1、2
	}

	// 套路 3：只要值（第一个用下划线 _ 占位，表示“扔掉不要”）
	for _, v := range fruits {
		fmt.Println(v) // 输出：苹果、香蕉、橘子
	}

	// key-value 场景
	ages := map[string]int{
		"妈妈": 60,
		"奶奶": 80,
	}

	for k, v := range ages {
		fmt.Println(k, v)
	}
}
