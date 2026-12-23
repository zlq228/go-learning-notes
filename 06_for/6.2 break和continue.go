package main

import "fmt"

func main() {
	// continue：跳过本轮剩下的代码，直接进入下一轮。
	// break：直接终止整个循环。

	for i := 0; i < 5; i++ {
		if i == 2 {
			fmt.Println("i=2,continue")
			continue // 跳过 2
		}
		if i == 4 {
			fmt.Println("i=4,break")
			break // 到 4 直接结束
		}
		fmt.Println(i) // 输出：0 1 3
	}

	// 嵌套循环直接跳出外层
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				break outer // 直接跳出外层循环
			}
			fmt.Println(i, j)
		}
	}
}
