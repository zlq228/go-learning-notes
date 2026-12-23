# 05 条件判断

[CSDN if 与 switch](https://blog.csdn.net/weixin_72832818/article/details/171908762)

## 同样是 85 分，为什么两次结果不同？

在项目根目录分别运行这两个程序。第一个输入 `85`。第二个先输入 `周六`，回车后再输入 `85`。

```bash
go run "05_if_switch/5.1 if.go"
go run "05_if_switch/5.2 switch.go"
```

| 示例 | 90 分及以上 | 80–89 分 | 60–79 分 | 60 分以下 |
| --- | --- | --- | --- | --- |
| [if / else if](./5.1%20if.go) | 优秀 | 良好 | 及格 | 不及格 |
| [switch](./5.2%20switch.go) | 优秀 | 及格 | 及格 | 不及格 |

差别出在分档规则。`if` 示例单独给 80 到 89 分设了“良好”。`switch` 示例判断完 `score >= 90` 就接着判断 `score >= 60`，所以 85 分会落到“及格”。

要让两种写法给出相同结果，可以在 `switch` 中加上 80 分这一档。下面的条件从高到低排列，命中第一项就结束。

```go
switch {
case score >= 90:
    fmt.Println("优秀")
case score >= 80:
    fmt.Println("良好")
case score >= 60:
    fmt.Println("及格")
default:
    fmt.Println("不及格")
}
```

## switch 什么时候会继续往下执行？

判断星期时，`case "周六", "周日"` 把两种输入放在同一个分支里。匹配成功就会打印“周末”，不需要额外写 `break`。

再看文件最后一段。`n` 的值是 1，但终端会依次出现“执行 1”和“也会执行 2”。这里的 `fallthrough` 让程序直接进入下一个分支的代码，不再检查 `n` 是否等于 2。

---

← [04 数组、切片与 map](../04_array/README.md)　·　[返回首页](../README.md)　·　[06 循环控制](../06_for/README.md) →
