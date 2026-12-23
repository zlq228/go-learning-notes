# 01 变量与常量

[CSDN · 变量定义、输入输出与基本数据类型](https://blog.csdn.net/weixin_72832818/article/details/171670349)

## 同一个名字，四种写法

[变量定义](./1、变量定义.go)里，前四个变量存的都是 `"福福"`。把这几行放在一起，就能看出哪些信息可以交给编译器推断。

```go
var dog1 string
dog1 = "福福"
var dog2 string = "福福"
var dog3 = "福福"
dog4 := "福福"
```

`dog1` 声明后先得到字符串的零值 `""`，随后才赋值。`dog2` 同时写明类型和初始值。到 `dog3` 和 `dog4`，编译器已经能从右边推断出类型是 `string`。

`:=` 只能用在函数内。像示例中的 `height` 这样放在函数外的变量，需要用 `var` 声明。确定不再改变的值可以声明成常量，比如 `const d = "ddd"`。

## 为什么能访问 Car，却不能访问 cat？

[kuabao 包](./kuabao/kuabao.go)里声明了两个包级变量。Go 用名字的首字母大小写控制它们能否被其他包访问。`Car` 已导出，导入这个包后就可以读 `kuabao.Car`。`cat` 只在本包内可见。

在项目根目录运行下面的命令。导入路径开头的 `goStudyProject` 来自 [go.mod](../go.mod) 的模块名。

```bash
go run "01_variable/1、变量定义.go"
```

开头四行都是 `福福`，最后一行是 `利利`。中间的 `1210` 是两次打印连在了一起，`age()` 先输出 `12`，没有换行，接下来又输出了 `height` 的值 `10`。

---

← [00 Hello World](../00_helloworld/README.md)　·　[返回首页](../README.md)　·　[02 输入与输出](../02_input_output/README.md) →
