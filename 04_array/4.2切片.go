package main

import (
	"fmt"
	"slices"
	"sort"
)

func main() {
	// 0.数组和切片的区别
	var numArr [3]int = [3]int{1, 2, 3} // 类型为[3]int，长度之后都不可变
	var nuList []int = []int{1, 2, 3}   // 类型为[]int，长度之后可变

	fmt.Println(numArr)
	fmt.Println(nuList)

	// 1.切片：有点像 Java 的 List 的感觉
	var strList []string
	fmt.Println(strList == nil) // true, 切片未初始化的状态

	// 1.1 切片初始化的几种方式
	var strList1 []string = []string{} // 方法1
	fmt.Println(strList1 == nil)       // false,初始化后不为null了

	var strList2 = []string{}              // 方法2:方法1的省略写法
	var strList3 = []string{"a", "b", "c"} // 方法3:直接给予初始化的元素值
	fmt.Println(strList2 == nil)           // false
	fmt.Println(strList3 == nil)           // false

	// 方法4:make([]type, length, capacity)
	// length：“当前已有多少元素”；capacity：“底层数组总共分配的空间大小”
	var strList4 = make([]string, 3)
	fmt.Println(strList4) // [  ]
	// %q - 带引号打印
	fmt.Printf("%q\n", strList4) // 结果：["" "" ""]

	// 如果创建的是int类型的切片
	numArr1 := make([]int, 3)
	fmt.Println(numArr1) // [0 0 0] 默认赋零值

	// 1.2 添加元素
	strList4 = append(strList4, []string{"a", "b", "c"}...) // ... :表示把切片“打散”成一个个独立元素
	fmt.Println(strList4)                                   // [   a b c]
	strList4 = append(strList4, "efg")
	fmt.Println(strList4)        // [   a b c efg]
	fmt.Printf("%q\n", strList4) // ["" "" "" "a" "b" "c" "efg"]

	// 1.3 切片排序
	var list = []int{4, 5, 3, 2, 7}
	fmt.Println("排序前:", list) // 排序前: [4 5 3 2 7]

	sort.Ints(list)
	fmt.Println("升序:", list) // 升序: [2 3 4 5 7]

	slices.Reverse(list)
	fmt.Println("降序:", list) // 降序: [7 5 4 3 2]

	// sort下面的函数能快捷升序，但降序比较复杂
	// sort.IntSlice() - 表明给list挂上一个升序的规则，不做实际升序排序
	// sort.Reverse() - “规则反转器”，把升序规则反转，变成降序规则
	// sort.Sort() - 真正实际排序
	sort.Sort(sort.Reverse(sort.IntSlice(list)))

}
