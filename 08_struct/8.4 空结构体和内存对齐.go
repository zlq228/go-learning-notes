package main

import (
	"fmt"
	"time"
	"unsafe"
)

// 1. 用 map 实现类似 Java HashSet 的去重效果
func languageSet() {
	set := make(map[string]struct{})
	set["go"] = struct{}{}
	set["java"] = struct{}{}
	set["go"] = struct{}{}
	fmt.Println(len(set)) // 2

	if _, ok := set["go"]; ok {
		fmt.Println("go 存在于集合中")
	}

	delete(set, "java")
	fmt.Println("删除后元素个数:", len(set)) // 1
}

// 2. channel 只发完成信号
func waitForTask() {
	done := make(chan struct{})
	go func() {
		fmt.Println("子任务：开始干活...")
		time.Sleep(time.Second)
		fmt.Println("子任务：干完了！")
		done <- struct{}{}
	}()

	<-done
	fmt.Println("主任务：收到完成信号，继续往下执行")
}

// 3. 学生签到，同一个学号只算一次
func studentSignIn() {
	set := make(map[int]struct{})
	for _, id := range []int{1001, 1002, 1001} {
		set[id] = struct{}{}
	}
	fmt.Println("签到人数", len(set)) // 2

	if _, ok := set[1001]; ok {
		fmt.Println("1001 已签到")
	}
	delete(set, 1002)

	done := make(chan struct{})
	go func() {
		fmt.Println("最终签到人数", len(set)) // 1
		done <- struct{}{}
	}()
	<-done
	fmt.Println("统计完成")
}

// 4. 内存对齐
type BadStruct struct {
	a int8
	b int64
	c int32
}

type GoodStruct struct {
	a int8
	c int32
	b int64
}

func main() {
	fmt.Println("struct{} 大小:", unsafe.Sizeof(struct{}{})) // 0
	languageSet()
	waitForTask()
	studentSignIn()

	// 只交换 b 和 c 的位置。下面是 arm64 上的结果
	// | a(1) | 补7 | b(8) | c(4) | 补4 |
	var t1 BadStruct
	fmt.Println("b 和 c 的偏移量", unsafe.Offsetof(t1.b), unsafe.Offsetof(t1.c)) // 8 16
	fmt.Println("BadStruct 大小:", unsafe.Sizeof(t1))                         // 24

	// | a(1) | 补3 | c(4) | b(8) |
	var t2 GoodStruct
	fmt.Println("c 和 b 的偏移量", unsafe.Offsetof(t2.c), unsafe.Offsetof(t2.b)) // 4 8
	fmt.Println("GoodStruct 大小:", unsafe.Sizeof(t2))                        // 16
}
