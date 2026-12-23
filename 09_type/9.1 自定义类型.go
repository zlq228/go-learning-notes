package main

import "fmt"

func main() {
	fmt.Println("1. 普通 int")
	showResultByInt(0)
	showResultByInt(7)
	showResultByInt(8)

	fmt.Println("2. 自定义类型 Code")
	showResultByCode(SuccessCode)
	showResultByCode(ValidCode)
	showResultByCode(ServiceErrCode)
	showResultByCode(Code(99)) // 99 未知响应码

	fmt.Println("3. 参数类型检查（误传成绩）")
	wrongArgument()

	fmt.Println("4. 类型比较与转换")
	compareCode()
}

// 1. 普通 int

// 提示信息
func getMsg(code int) string {
	switch code {
	case 0:
		return "成功"
	case 7:
		return "校验失败"
	case 8:
		return "服务错误"
	default:
		return "未知响应码"
	}
}

// 响应码判断
func showResultByInt(code int) {
	fmt.Println(code, getMsg(code))
	if code == 0 { // 提交成功
		fmt.Println("清空成绩输入框")
	}
	if code == 8 { // 服务错误
		fmt.Println("显示重试按钮")
	}
}

// 2. 自定义类型 Code

// 类型定义
type Code int // 底层类型是 int

// 响应码常量
const (
	SuccessCode    Code = 0
	ValidCode      Code = 7
	ServiceErrCode Code = 8
)

// 方法一  获取提示信息
func (c Code) GetMsg() string {
	switch c {
	case SuccessCode:
		return "成功"
	case ValidCode:
		return "校验失败"
	case ServiceErrCode:
		return "服务错误"
	default:
		return "未知响应码"
	}
}

// 方法二  判断是否成功
func (c Code) IsSuccess() bool {
	return c == SuccessCode
}

// 方法三  判断能否重试
func (c Code) CanRetry() bool {
	return c == ServiceErrCode // 只允许服务出错时重试
}

// 方法调用
func showResultByCode(code Code) {
	fmt.Println(code, code.GetMsg())
	if code.IsSuccess() {
		fmt.Println("清空成绩输入框")
	}
	if code.CanRetry() {
		fmt.Println("显示重试按钮")
	}
}

// 3. 参数类型检查（误传成绩）
func wrongArgument() {
	score := 0
	showResultByInt(score) // 误把 0 分当成提交成功
	// showResultByCode(score) // 编译失败，score 是 int
}

// 4. 类型比较与转换
func compareCode() {
	code := ValidCode
	num := 7
	fmt.Printf("%T %T\n", code, num) // main.Code int

	// 直接比较
	fmt.Println("code == 7", code == 7) // true，7 是无类型常量
	// fmt.Println(code == num) // 编译失败，num 的类型是 int

	// 显式转换
	fmt.Println("int(code) == num", int(code) == num)   // true
	fmt.Println("code == Code(num)", code == Code(num)) // true
}
