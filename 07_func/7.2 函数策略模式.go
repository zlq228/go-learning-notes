package main

import "fmt"

/*
*
场景：用户输入 1 个数字

	1 - 注册
	2 - 登录
	3 - 个人中心
	4 - 注销
*/
func register() {
	fmt.Println("用户注册")
}

func login() {
	fmt.Println("用户登录")
}

func userCenter() {
	fmt.Println("个人中心")
}

func logout() {
	fmt.Println("用户注销")
}

func main() {
	fmt.Println("请根据如下选择输入一个数字\n" +
		"1 - 注册\n" +
		"2 - 登录\n" +
		"3 - 个人中心\n" +
		"4 - 注销\n" +
		"请输入您选择的数字：")
	var num int
	fmt.Scan(&num)
	//fmt.Println(num)

	// 方法一：Switch
	switch num {
	case 1:
		register()
	case 2:
		login()
	case 3:
		userCenter()
	case 4:
		logout()
	}

	// 方法2 - 优化：策略模式
	var funcMap = map[int]func(){
		1: register,
		2: login,
		3: userCenter,
		4: logout,
	}
	//funcMap[num]()
	if fn, ok := funcMap[num]; ok {
		fn()
	} else {
		fmt.Println("无效选择")
	}

}
