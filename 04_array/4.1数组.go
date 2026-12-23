package main

import "fmt"

func main() {
	// 和Java的数组类似
	// 实际 Go 开发中，除非明确需要固定长度，否则绝大多数场景都直接用切片 []string

	// 创建数组并直接赋值
	var numArr [3]int = [3]int{1, 2, 3} // 类型为[3]int，长度之后都不可变
	fmt.Println(numArr)

	// [...] 表示由编译器根据初始化元素的数量，自动推断数组的长度
	// 等价于 var strArr = [3]string{"a", "b", "c"}
	var strArr = [...]string{"a", "b", "c"}
	fmt.Println(strArr)

	// 先创建数组，再赋值
	var numArr2 []int
	numArr2 = []int{1, 2, 3}
	fmt.Println(numArr2)

	// 获取数组长度
	fmt.Println(len(numArr2))

	// 根据索引修改单个元素值
	numArr2[0] = 100
	fmt.Println(numArr2) // [100 2 3]

}
