package main

import "fmt"

/**
闭包 - 一个“自带私有数据（有记忆）”的函数
*/

// 注意返回值类型是 func() int —— 意思是：它返回的不是数字，而是一个“新函数”
func create() func() int {
	// ===== 【阶段 1】：调用 create() 时立刻执行 =====
	x := 0

	// 这里只是“定义并返回一个函数”，大括号里面的代码此刻【不会执行】！
	return func() int {
		// ===== 【阶段 2】：以后每次调用返回的新函数时，才执行这里 =====
		x++
		return x
	}
}

func main() {
	fn := create() // 执行【阶段 1】：创建 x = 0，拿到那个匿名函数（此时 x++ 还没跑！）

	fmt.Println(fn()) // 执行【阶段 2】：x 变成 1，返回 1
	fmt.Println(fn()) // 执行【阶段 2】：x 变成 2，返回 2
}
