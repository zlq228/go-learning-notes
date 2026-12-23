# 07 函数

[CSDN · 函数与策略模式](https://blog.csdn.net/weixin_72832818/article/details/172059487) · [CSDN · 闭包](https://blog.csdn.net/weixin_72832818/article/details/172058529) · [CSDN · init 与 defer](https://blog.csdn.net/weixin_72832818/article/details/172319878)

## 一个函数能接收多少个数，返回几个值？

[简单函数示例](./7.1%20简单函数.go)把求和函数写成了 `func numPrint(numList ...int)`。`...int` 表示可以传入零个或多个整数。函数内部把 `numList` 当作切片遍历，所以 `numPrint()` 打印的和是 0，`numPrint(1, 2, 3, 4)` 打印的和是 10。

同一个文件里还定义了 `return2() (int, string)`。在 `main` 中加上下面两行，一次调用就能分别拿到整数 `2` 和字符串 `"two"`。第 02 章中 `n, err := fmt.Scan(&age)` 用的也是多返回值。

```go
id, label := return2()
fmt.Println(id, label) // 2 two
```

## 为什么调用两次，结果依次是 1 和 2？

在项目根目录运行[闭包计数器](./7.3%20闭包.go)。

```bash
go run "07_func/7.3 闭包.go"
```

```go
func create() func() int {
    x := 0
    return func() int {
        x++
        return x
    }
}
```

`fn := create()` 执行到 `return` 时，`x` 还是 0。返回的函数保留了对这个变量的访问，这就是闭包。第一次调用 `fn()` 才执行 `x++`，于是返回 1。第二次调用沿用上次的 `x`，返回 2。

要验证两个计数器会不会互相影响，可以在 `main` 中试试下面这段。

```go
a := create()
b := create()
fmt.Println(a(), a(), b()) // 1 2 1
```

每次调用 `create()` 都会创建一个新的 `x`。两次调用 `a()` 改的是同一个变量，`b()` 用的是另一个。

## 函数也能放进 map

[菜单示例](./7.2%20函数策略模式.go)里，输入 `2` 会看到两次“用户登录”。前一次由 `switch` 调用 `login()`，后一次是用 `2` 从 `map[int]func()` 里取出函数再调用。两种写法在同一个程序里先后执行了。

Java 里可以用 `Map<Integer, Runnable>` 保存一组无参数、无返回值的操作。Go 里直接把值类型写成 `func()`。这里要分清两步，`fn` 代表函数本身，`fn()` 才会执行它。

```go
if fn, ok := funcMap[num]; ok {
    fn()
} else {
    fmt.Println("无效选择")
}
```

7.1 里也能看到这个区别。`fmt.Println(name)` 打印的是函数值，通常显示为一个地址。如果想看到返回的字符串 `aaa`，要写 `fmt.Println(name())`。

## 传指针时，复制的是什么？

[参数传递示例](./7.4%20值传递和引用传递.go)里，两个函数的参数都是按值传递的。一个复制整数，另一个复制指向整数的指针。

| 调用 | 形参收到的副本 | 结果 |
| --- | --- | --- |
| `add(num)` | 整数 `2` | 函数里的 `&num` 和外面的地址不同 |
| `add2(&num2)` | 指向 `num2` 的指针 | 两个指针指向同一个整数，`(*num)++` 让外面的值从 2 变成 3 |

代码里有几行用 `Println` 打印地址，所以输出中会保留字面量 `%p`。比较它后面的地址即可，具体数字随运行变化。

## init 和 defer 的执行顺序

[init 示例](./7.5%20init函数.go)在同一个文件中定义了三个 `init`。它们按出现顺序执行完才进入 `main`，所以能读到第一个 `init` 写入的 `db = 100`。

[defer 示例](./7.6%20defer函数.go)在 `main` 返回时，按登记顺序的逆序执行延迟调用。最后登记的匿名函数最先执行，给 `name` 赋值并打印。

| 顺序 | 7.5 的输出 | 7.6 的输出 |
| --- | --- | --- |
| 1 | `init-1` | `name: 大牛` |
| 2 | `init-2` | `defer1` |
| 3 | `init-3` | `defer2` |
| 4 | `main` | `hello` |
| 5 | `db: 100` | `world` |

## 运行其余示例

在根目录逐条执行。运行 7.2 时输入 `2` 可以复现上面的菜单结果。

```bash
go run "07_func/7.1 简单函数.go"
go run "07_func/7.2 函数策略模式.go"
go run "07_func/7.4 值传递和引用传递.go"
go run "07_func/7.5 init函数.go"
go run "07_func/7.6 defer函数.go"
```

---

← [06 循环控制](../06_for/README.md)　·　[返回首页](../README.md)　·　[08 结构体](../08_struct/README.md) →
