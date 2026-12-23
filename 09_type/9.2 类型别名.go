package main

import "fmt"

func main() {
	fmt.Println("1. 类型别名的特性")
	aliasFeatures()

	fmt.Println("2. 类型改名")
	studentAlias()

	fmt.Println("3. 按学号查姓名")
	findStudent()
}

// 1. 类型别名的特性

// 别名定义
type AliasCode = int

func aliasFeatures() {
	// 特性一  类型不变
	var code AliasCode = 7
	num := 7
	fmt.Printf("类型 %T %T\n", code, num) // int int

	// 特性二  直接比较
	fmt.Println("code == num", code == num) // true

	// 特性三  双向赋值
	num = 8
	code = num
	fmt.Println("int 赋给 AliasCode", code) // 8

	code = 0
	num = code
	fmt.Println("AliasCode 赋给 int", num) // 0
}

// 特性四  不能单独绑定方法
// func (c AliasCode) GetMsg() string { return "成功" } // 编译失败，不能给内置类型 int 添加方法

// 2. 类型改名

// 新类型名
type Student struct {
	Name  string
	Score float64
}

// 兼容旧名称
type Stu = Student

func (s Student) Passed() bool {
	return s.Score >= 60
}

// 共用原类型的方法
func studentAlias() {
	stu := Stu{Name: "大牛", Score: 88.5}
	fmt.Printf("%T\n", stu)           // main.Student
	fmt.Println("是否及格", stu.Passed()) // true
}

// 3. 按学号查姓名
func findStudent() {
	names := map[int]string{1001: "大牛", 1002: "大鸭"}

	// 自定义类型  需要转换
	type ID int
	var id1 ID = 1001
	// fmt.Println(names[id1]) // 编译失败，map 的键是 int
	fmt.Println("names[int(id1)]", names[int(id1)]) // 大牛

	// 类型别名  直接使用
	type AliasID = int
	var id2 AliasID = 1001
	fmt.Println("names[id2]", names[id2]) // 大牛
}
