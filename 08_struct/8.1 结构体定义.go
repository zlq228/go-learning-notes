package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Score float64
}

// Go 里常用 New 开头的普通函数设置初始值
func NewStudent(name string) *Student {
	return &Student{Name: name, Age: 18, Score: 60}
}

func addAgeByValue(s Student) {
	s.Age++
	fmt.Println("函数里的年龄", s.Age)
}

func addAgeByPointer(s *Student) {
	s.Age++
	fmt.Println("函数里的年龄", s.Age)
}

// 加一个班级字段，看看按顺序赋值时有什么变化
type ClassStudent struct {
	Name  string
	Age   int
	Class string
	Score float64
}

func studentWithClass() {
	var stu1 ClassStudent
	fmt.Println(stu1)                            // { 0  0}
	fmt.Printf("%q %q\n", stu1.Name, stu1.Class) // "" ""
	fmt.Printf("%+v\n", stu1)                    // {Name: Age:0 Class: Score:0}

	// 写了字段名，可以调换顺序，也可以只填一部分
	stu2 := ClassStudent{Class: "一班", Name: "大牛"}
	fmt.Println(stu2) // {大牛 0 一班 0}

	stu3 := ClassStudent{"大鸭", 19, "二班", 88.5}
	fmt.Println(stu3)

	stu4 := &ClassStudent{Name: "大羊", Age: 20, Class: "一班"}
	stu4.Score = 99
	fmt.Println(stu4) // &{大羊 20 一班 99}

	var p *ClassStudent
	fmt.Println(p == nil) // true
	// p.Name = "大牛" // 指针还是 nil，直接赋值会 panic
}

func main() {
	// 1. 结构体的四种初始化方式
	// 方法1 只声明不赋值
	var s1 Student
	fmt.Printf("s1: %+v\n", s1) // {Name: Age:0 Score:0}

	// 方法2 按字段名初始化
	s2 := Student{Name: "张三", Age: 18, Score: 95.5}
	fmt.Printf("s2: %+v\n", s2)

	// 方法3 省略字段名，按定义顺序填全
	s3 := Student{"李四", 19, 88.0}
	fmt.Printf("s3: %+v\n", s3)

	// 方法4 取地址创建结构体指针
	s4 := &Student{Name: "王五", Age: 20}
	s4.Score = 99               // 等价于 (*s4).Score = 99
	fmt.Printf("s4: %+v\n", s4) // &{Name:王五 Age:20 Score:99}

	fmt.Printf("%+v\n", NewStudent("张三")) // &{Name:张三 Age:18 Score:60}
	studentWithClass()

	// 2. 结构体赋值
	stu := Student{Name: "小明", Age: 18}
	stu2 := stu
	fmt.Println(stu == stu2)   // true，含切片或 map 字段的结构体不能这样比较
	fmt.Println(&stu == &stu2) // false
	stu2.Age++
	fmt.Println(stu.Age, stu2.Age) // 18 19

	// 3. 给同一个学生加一岁
	addAgeByValue(stu)                // 函数里是 19
	fmt.Println("值传递后 Age:", stu.Age) // 18

	addAgeByPointer(&stu)              // 函数里也是 19
	fmt.Println("指针传递后 Age:", stu.Age) // 19
}
