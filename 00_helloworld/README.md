# 00 Hello World

[查看源码](./helloworld.go)

## 第一个程序从哪里开始执行？

在 Java 里，刚开始写 Hello World 时，我会先建一个类，再把 `main` 方法写进去。Go 里可以直接在 `main` 包中定义入口函数。

```go
package main

import "fmt"

func main() {
    fmt.Print("Hello World")
}
```

`package main` 声明这个包用来构建可执行程序。`import "fmt"` 引入标准库里的格式化输入输出工具。程序完成初始化后，就会调用 `main()`。

## 运行

在项目根目录查看 Go 版本，再运行本章的文件。[go.mod](../go.mod) 指定的版本是 Go 1.27。

```bash
go version
go run "00_helloworld/helloworld.go"
```

终端会显示 `Hello World`。如果下一行提示符紧跟在文字后面，是因为 `fmt.Print` 没有自动换行。换用 `fmt.Println` 就会在末尾加上换行符。

---

[返回首页](../README.md)　·　[01 变量与常量](../01_variable/README.md) →
