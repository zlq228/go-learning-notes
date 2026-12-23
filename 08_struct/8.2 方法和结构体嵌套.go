package main

import "fmt"

// 1. 方法和接收者
type BankAccount struct {
	Owner   string
	Balance float64
}

// 值接收者
func (a BankAccount) ShowBalance() {
	fmt.Printf("%s 当前余额：%.2f\n", a.Owner, a.Balance)
}

// 指针接收者，去掉 * 后改的就是副本了
func (a *BankAccount) Deposit(amount float64) {
	if amount <= 0 {
		return
	}
	a.Balance += amount
}

// 2. 普通嵌套和匿名嵌入
type Address struct {
	City string
}

type Person struct {
	Name string
	Age  int
	Addr Address
}

func (p Person) SayHello() {
	fmt.Println("我叫" + p.Name)
}

type Student1 struct {
	Info  Person
	Class string
}

type Student2 struct {
	Person
	Class string
}

func studentInfo() {
	p := Person{Name: "大牛", Age: 18, Addr: Address{City: "杭州"}}
	fmt.Println(p.Addr.City) // 杭州

	// 普通嵌套
	stu1 := Student1{Info: p, Class: "一班"}
	fmt.Println(stu1.Info.Name)
	stu1.Info.SayHello()

	// 匿名嵌入
	stu2 := Student2{Person: p, Class: "一班"}
	fmt.Println(stu2.Name) // 等价于 stu2.Person.Name
	stu2.SayHello()        // 等价于 stu2.Person.SayHello()

	stu2.Name = "大鸭"
	fmt.Println(stu2.Person.Name, stu1.Info.Name) // 大鸭 大牛
	// stu2 = Student2{Name: "大鸭"} // 初始化时不能省略 Person 这一层
}

// 3. 组合复用
type Animal struct {
	Name string
}

func (a *Animal) Eat() {
	fmt.Println(a.Name, "正在吃东西")
}

type Dog struct {
	Animal
	Breed string
}

func (d *Dog) Bark() {
	fmt.Println(d.Name, "汪汪叫！")
}

func main() {
	acc := BankAccount{Owner: "小红", Balance: 100}
	acc.ShowBalance() // 小红 当前余额：100.00
	acc.Deposit(50)   // 等价于 (&acc).Deposit(50)
	acc.ShowBalance() // 小红 当前余额：150.00

	acc2 := BankAccount{Owner: "大牛", Balance: 100}
	acc2.Deposit(-50)
	acc2.ShowBalance() // 大牛 当前余额：100.00

	studentInfo()

	d := Dog{
		Animal: Animal{Name: "旺财"},
		Breed:  "金毛",
	}
	fmt.Println("名字:", d.Name)
	d.Eat()  // 旺财 正在吃东西
	d.Bark() // 旺财 汪汪叫！
}
