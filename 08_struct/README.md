# 08 结构体

[CSDN 结构体（struct）](https://blog.csdn.net/weixin_72832818/article/details/172792363)

## 练习和源码

| 示例 | 运行时可以观察什么 |
| --- | --- |
| [8.1 结构体定义](./8.1%20结构体定义.go) | 四种初始化方式、`NewStudent`、结构体赋值和传参 |
| [8.2 方法和结构体嵌套](./8.2%20方法和结构体嵌套.go) | 小红存钱、学生信息的两种写法、旺财调用 `Eat()` 和 `Bark()` |
| [8.3 结构体标签和 JSON 序列化](./8.3%20结构体标签和JSON序列化.go) | 机械键盘转成 JSON 后剩下哪些字段，能不能通过 JSON 改掉鼠标的成本价 |
| [8.4 空结构体和内存对齐](./8.4%20空结构体和内存对齐.go) | 语言去重、任务完成通知、学生签到、调整字段顺序后的内存占用 |

在项目根目录分别运行，每个文件都有自己的 `main()`。

```bash
go run "08_struct/8.1 结构体定义.go"
go run "08_struct/8.2 方法和结构体嵌套.go"
go run "08_struct/8.3 结构体标签和JSON序列化.go"
go run "08_struct/8.4 空结构体和内存对齐.go"
```

## 四个字段，为什么只看见两个 0？

8.1 里的 `Student` 和文章一样，有姓名、年龄和成绩三个字段。我把原来多一个班级的练习放在 `ClassStudent` 里，方便对照。

```go
type ClassStudent struct {
    Name  string
    Age   int
    Class string
    Score float64
}

var stu1 ClassStudent
fmt.Println(stu1)
fmt.Printf("%+v\n", stu1)
```

```text
{ 0  0}
{Name: Age:0 Class: Score:0}
```

`Name` 和 `Class` 都是空字符串，直接打印时只看得见用来分隔字段的空格。两个 0 分别对应 `Age` 和 `Score`。

按字段名赋值时可以跳过一些字段，也可以先写班级再写姓名。省略字段名时，班级就得放在年龄和成绩之间。

```go
stu2 := ClassStudent{Class: "一班", Name: "大牛"}
stu3 := ClassStudent{"大鸭", 19, "二班", 88.5}
```

## 函数里已经是 19 岁了，为什么外面还是 18 岁？

两次调用都执行了 `s.Age++`。`addAgeByValue(stu)` 收到一份学生信息的副本，改完后，`main` 里的小明还是 18 岁。`addAgeByPointer(&stu)` 收到的是地址的副本，通过这个地址改到的就是 `main` 里的小明。

8.2 里也可以做个小实验。把 `Deposit` 的接收者从 `*BankAccount` 改成 `BankAccount`，再让小红存入 50 元。方法里加了 50 元，回到 `main` 查看余额时仍然是 100 元。

---

← [07 函数](../07_func/README.md)　·　[返回首页](../README.md)　·　[09 自定义类型和类型别名](../09_type/README.md) →
