# 06 循环控制

[CSDN 循环控制](https://blog.csdn.net/weixin_72832818/article/details/171909430)

## 在 Go 里怎么写 while？

[循环示例](./6.1%20for循环.go)里有一段从 5 开始的倒计时。在 Java 里会用 `while (n > 0)`，在 Go 里只给 `for` 写一个条件就行。

```go
n := 5
for n > 0 {
    fmt.Println(n)
    n--
}
```

同一个文件还演示了从 1 加到 100，结果是 `5050`。如果只想循环 5 次，从 Go 1.22 起可以直接写 `for i := range 5`，此时 `i` 依次取 0 到 4。

遍历切片时，`for i := range fruits` 取到的是下标。要拿到水果名，就写 `for _, v := range fruits`，用 `_` 忽略下标。

## 为什么循环只打印了 0、1、3？

在项目根目录分别运行这两个文件，观察[第二个程序](./6.2%20break和continue.go)开头的五行。

```bash
go run "06_for/6.1 for循环.go"
go run "06_for/6.2 break和continue.go"
```

```text
0
1
i=2,continue
3
i=4,break
```

当 `i` 等于 2 时，`continue` 跳过本轮剩下的打印语句，下一轮继续处理 3。当 `i` 等于 4 时，`break` 结束整个循环。

第二段有两层循环。走到 `i == 1` 且 `j == 1` 时，`break outer` 会跳出标记为 `outer` 的外层循环，所以最后打印的一对下标是 `1 0`。如果只写 `break`，外层还会继续处理 `i == 2`。

---

← [05 条件判断](../05_if_switch/README.md)　·　[返回首页](../README.md)　·　[07 函数](../07_func/README.md) →
