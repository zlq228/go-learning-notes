# 从 Java 到 Go · 我的 Go 语言学习笔记

学 Go 的时候，我常拿以前写 Java 的习惯做对照。比如给 `ArrayList` 预留 3 个位置，列表一开始是空的。换成 `make([]string, 3)`，再追加 `"a"`，怎么就有 4 个元素了？[切片练习](./04_array/README.md)里可以直接看到原因。

我把练习代码、运行结果和遇到的问题记在这里，完整的讲解发在 [CSDN · 一天能打一百个哈欠](https://blog.csdn.net/weixin_72832818)。

**正在练习**　[09 自定义类型和类型别名](./09_type/README.md) · [9.1 自定义类型](./09_type/9.1%20自定义类型.go) · [9.2 类型别名](./09_type/9.2%20类型别名.go)

## 章节与文章

点击章节查看笔记和源码，点击右侧文章阅读我的 CSDN 原文。第 01–03 章共用一篇基础笔记，第 07 章按主题分成了三篇。

| 章节 | 练习内容 | CSDN 原文 |
| --- | --- | --- |
| [00 Hello World](./00_helloworld/README.md) | 配好环境，运行第一个 Go 程序 | — |
| [01 变量与常量](./01_variable/README.md) | 声明变量、类型推断、跨包访问 | [变量定义、输入输出与基本数据类型](https://blog.csdn.net/weixin_72832818/article/details/171670349) |
| [02 输入与输出](./02_input_output/README.md) | 读取名字和年龄，格式化输出 | [变量定义、输入输出与基本数据类型](https://blog.csdn.net/weixin_72832818/article/details/171670349) |
| [03 基本数据类型](./03_data_type/README.md) | 整数、浮点数、字符、字符串和零值 | [变量定义、输入输出与基本数据类型](https://blog.csdn.net/weixin_72832818/article/details/171670349) |
| [04 数组、切片与 map](./04_array/README.md) | 追加元素、排序、按学号查姓名 | [数组、切片与字典](https://blog.csdn.net/weixin_72832818/article/details/171822048) |
| [05 条件判断](./05_if_switch/README.md) | 判断成绩等级和工作日 | [if 与 switch](https://blog.csdn.net/weixin_72832818/article/details/171908762) |
| [06 循环控制](./06_for/README.md) | 求和、遍历、跳出嵌套循环 | [for、break 与 continue](https://blog.csdn.net/weixin_72832818/article/details/171909430) |
| [07 函数](./07_func/README.md) | 参数与返回值、菜单分发、闭包计数器、执行顺序 | [函数与策略模式](https://blog.csdn.net/weixin_72832818/article/details/172059487) · [闭包](https://blog.csdn.net/weixin_72832818/article/details/172058529) · [init 与 defer](https://blog.csdn.net/weixin_72832818/article/details/172319878) |
| [08 结构体](./08_struct/README.md) | 初始化与传参、方法与嵌入、JSON 标签、空结构体和内存对齐 | [结构体（struct）](https://blog.csdn.net/weixin_72832818/article/details/172792363) |
| [09 自定义类型和类型别名](./09_type/README.md) | 用 `int` 和 `Code` 处理响应码、用别名兼容旧类型名、按学号查姓名 | — |

## 运行一个例子

[go.mod](./go.mod) 指定 Go 1.27。用 Go 1.27 或更高版本，在项目根目录运行[闭包计数器](./07_func/7.3%20闭包.go)。

```bash
go run "07_func/7.3 闭包.go"
```

```text
1
2
```

两次调用用的是同一个计数器。想看看重新创建计数器会怎样，可以接着读[第 07 章](./07_func/README.md)。

有些目录里放了几个独立程序，每个都有自己的 `main()`。一次运行一个文件即可，直接运行整个目录会遇到 `main` 重复定义。文件名有空格时记得保留引号。

## 后续学习计划

结构体这章练习了给学生加一岁、用嵌入组合学生信息和把商品转成 JSON。接下来沿用学生和成绩的例子，逐步写到一个能查询学生信息的 HTTP 服务。

### 结构体、类型与接口

- [x] 练习结构体的几种初始化方式，用嵌入组合学生信息，给字段加上 JSON 标签。
- [ ] 分别传入 `Student` 和 `*Student` 修改成绩，比较调用后的结果。
- [x] 用学号比较 `type ID int` 和 `type ID = int`，看看什么时候需要显式转换。
- [ ] 让学生和老师都实现同一个接口，用一个函数打印两者的姓名。

### 并发与错误处理

- [ ] 用 `go` 启动一个统计成绩的任务，观察主函数先返回时会发生什么。
- [ ] 通过 `channel` 把统计结果传回主协程。
- [ ] 用 `select` 等待结果，超过指定时间就提示查询超时。
- [ ] 用 `sync.Map` 练习多个协程并发读写学生信息。
- [ ] 比较返回 `error` 和触发 `panic` 后的执行过程。

### 泛型、文件与测试

- [ ] 写一个泛型求和函数，让整数和浮点数成绩都能参与统计。
- [ ] 从文件读取成绩，处理文件不存在的情况。
- [ ] 把统计结果写入文件，分别尝试覆盖和追加。
- [ ] 给求和函数写单元测试，覆盖空切片、整数和小数。

### 反射

- [ ] 通过反射读取和修改值，比较传入变量和传入变量地址的区别。
- [ ] 读取 `Student` 的字段名、类型和标签。
- [ ] 根据结构体字段生成带占位符的 SQL 语句。

### 网络编程与部署

- [ ] 用 TCP 让客户端和服务端互发消息。
- [ ] 写一个按学号查询学生信息的 HTTP 接口，用 JSON 返回结果。
- [ ] 编译并部署服务，发起一次查询，核对返回的学生信息。
