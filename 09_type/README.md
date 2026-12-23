# 09 自定义类型和类型别名

在项目根目录分别运行 [9.1 自定义类型](./9.1%20自定义类型.go) 和 [9.2 类型别名](./9.2%20类型别名.go)。

```bash
go run "09_type/9.1 自定义类型.go"
go run "09_type/9.2 类型别名.go"
```

## 9.1 自定义类型

### 普通 int 和自定义类型 Code

| 提交成绩后 | `showResultByInt` | `showResultByCode` |
| --- | --- | --- |
| 显示提示信息 | `getMsg(code)` | `code.GetMsg()` |
| 提交成功就清空输入框 | `code == 0` | `code.IsSuccess()` |
| 允许重试就显示按钮 | `code == 8` | `code.CanRetry()` |

### 参数类型检查

提交成绩后，假设服务端返回了 7，表示校验失败。调用 `showResultByInt(7)` 会显示“校验失败”。如果误传了成绩 `score`，恰好成绩是 0，程序就会把它当成提交成功。

用 `int` 也能把 0、7、8 写成常量，把判断提取成函数。不过只要参数还是 `int`，编译器就分不清传进来的是成绩还是响应码。把参数改成 `Code` 后，直接传 `score` 就会编译失败。

### 类型比较与转换

同样是 7，为什么 `code == 7` 能编译，`code == num` 却不行？直接写的 7 是无类型常量，可以按 `Code` 来比较。写了 `num := 7` 以后，`num` 就是 `int` 变量了。比较时可以写 `int(code) == num`，也可以写 `code == Code(num)`。

## 9.2 类型别名

### 类型别名的特性

`type AliasCode = int` 给 `int` 起了个别名。

| 特性 | 对应代码 |
| --- | --- |
| 类型不变 | 用 `%T` 打印 `code` 和 `num`，结果都是 `int` |
| 直接比较 | `code == num` |
| 双向赋值 | `code = num` 和 `num = code` |
| 不能单独绑定方法 | 给 `AliasCode` 加方法就等于给内置类型 `int` 加方法，编译失败 |

### 类型改名

把 `Stu` 改名为 `Student` 时，先保留一行 `type Stu = Student`。旧代码还能写 `Stu{Name: "大牛", Score: 88.5}`，也能调用 `Student` 的 `Passed()` 方法。等所有用到 `Stu` 的地方都改完，再删掉这行别名。

### 按学号查姓名

沿用第 04 章的 [map 练习](../04_array/4.3字典map.go)。把 `type ID int` 改成 `type ID = int`，再把 `names[int(id1)]` 改成 `names[id1]`，就能和 `id2` 一样直接查到“大牛”。

---

← [08 结构体](../08_struct/README.md)　·　[返回首页](../README.md)
