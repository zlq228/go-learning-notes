package main

import "fmt"

func main() {
	// map - 无序 Key-Value 集合
	// 以 “学号-姓名” 的场景为例

	// map的初始化
	// 方式 1：字面量初始化
	var map1 map[int]string = map[int]string{1: "大牛", 2: "大羊", 3: "大鸭", 4: ""}
	fmt.Println(map1) // map[1:大牛 2:大羊 3:大鸭]

	//// 方式 2：使用 make 创建空 map
	//map2 := make(map[int]string)
	//
	//// 方式 3：空字面量
	//map3 := map[int]string{}

	//// 注意：map一定要初始化后才能赋值
	//var m map[string]int // 此时 m == nil
	////m["a"] = 1           // 运行直接 panic: assignment to entry in nil map

	// map 的增删改查

	// (1)增 - key 不存在就新增
	map1[10] = "大鸡"
	fmt.Println(map1[10]) // 大鸡
	fmt.Println(map1)     // map[1:大牛 2:大羊 3:大鸭 4: 10:大鸡]

	// (2)删 - 删除不存在的 key 也不会报错
	delete(map1, 10)
	fmt.Println(map1) // map[1:大牛 2:大羊 3:大鸭 4:]
	delete(map1, 20)  // map[1:大牛 2:大羊 3:大鸭 4:]

	// (3)改 - key 存在就覆盖
	map1[1] = "傻瓜大牛"
	fmt.Println(map1)

	// (4)查 - 获取map的元素 map[key]
	fmt.Println(map1[2]) // 大羊
	// 如果输入一个不存在的key，不报错，返回空字符串
	fmt.Printf("%q\n", map1[100]) // ""

	// 判断 key 是否真的存在 - 判断到底是原本的value就是空，还是key不存在
	value, ok := map1[100]
	fmt.Println(value, ok) //  false
	value, ok = map1[4]
	fmt.Println(value, ok) //  true

	// 在代码中使用
	val, ok := map1[999]
	if ok {
		fmt.Println("存在，值为:", val)
	} else {
		fmt.Println("不存在")
	}

	// 获取长度（注意：map 只有 len(m)，没有 cap(m)）
	fmt.Println(map1)      // map[1:傻瓜大牛 2:大羊 3:大鸭 4:]
	fmt.Println(len(map1)) // 4

	// 遍历（无序）
	// range - 遍历关键字（数组、切片、字典都可以使用）
	// for ... := range AAA：把 AAA 里的元素一个一个取出来循环处理

	// (1)同时拿 key 和 value
	for k, v := range map1 {
		fmt.Println(k, v)
	}

	// (2)只要 key（省略第 2 个变量即可）
	for k := range map1 {
		fmt.Println(k)
	}

	// (3)只要 value（用下划线 _ 占位，丢弃不需要的 key）
	for _, v := range map1 {
		fmt.Println(v)
	}
}
