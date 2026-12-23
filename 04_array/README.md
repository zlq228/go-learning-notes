# 04 数组、切片与 map

[CSDN 数组、切片与字典](https://blog.csdn.net/weixin_72832818/article/details/171822048)

## 为什么追加元素后，前面多了三个空字符串？

Java 的 `new ArrayList<String>(3)` 只预留容量，刚创建时 `size()` 是 0。我把这个习惯带到 Go 里，写下 `make([]string, 3)`，结果切片里已经有了三个元素。

```go
names := make([]string, 3)
names = append(names, "a")
fmt.Printf("%q\n", names) // ["" "" "" "a"]
```

`len` 表示当前能访问多少个元素，`cap` 表示从切片起点到底层数组末尾最多能容纳多少个元素。`append` 会从原长度之后开始追加。把长度和容量分开写，结果就很直观了。

| 初始写法 | 长度 | 容量 | 追加一个 `"a"` 后 |
| --- | --- | --- | --- |
| `make([]string, 3)` | 3 | 3 | `["" "" "" "a"]` |
| `make([]string, 0, 3)` | 0 | 3 | `["a"]` |

[切片示例](./4.2切片.go)一次追加了 `"a"`、`"b"`、`"c"`，又追加了 `"efg"`。用 `%q` 打印，能看清开头的三个空字符串。

```text
["" "" "" "a" "b" "c" "efg"]
```

## 数组和切片怎么区分？

看[数组示例](./4.1数组.go)里的声明。`[3]int` 把长度写进了类型，`[...]string{"a", "b", "c"}` 让编译器推断数组长度。文件末尾的 `numArr2` 虽然名字里有 `Arr`，但它声明成了 `[]int`，所以它是切片。

## 查到空字符串，能判断学号不存在吗？

[map 示例](./4.3字典map.go)中，学号 4 的姓名是空字符串，学号 100 没有登记。只看 `map1[4]` 和 `map1[100]`，结果都是 `""`。多接收一个布尔值就能分清这两种情况。

```go
value, ok := map1[100] // "" 和 false
value, ok = map1[4]    // "" 和 true
```

## 运行

在项目根目录分别执行。最后一个示例用 `range` 遍历 map，每次看到的顺序可能不同。

```bash
go run "04_array/4.1数组.go"
go run "04_array/4.2切片.go"
go run "04_array/4.3字典map.go"
```

---

← [03 基本数据类型](../03_data_type/README.md)　·　[返回首页](../README.md)　·　[05 条件判断](../05_if_switch/README.md) →
