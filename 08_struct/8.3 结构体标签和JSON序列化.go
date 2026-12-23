package main

import (
	"encoding/json"
	"fmt"
)

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price,omitempty"` // 价格为 0 时省略
	Password string  `json:"-"`               // 转换时忽略
	secret   string  // 小写开头，json 包读不到
}

func main() {
	// 1. 结构体转 JSON
	p1 := Product{ID: 101, Name: "机械键盘", Price: 0, Password: "123", secret: "hidden"}
	data, err := json.Marshal(p1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data)) // {"id":101,"name":"机械键盘"}

	// 2. JSON 转结构体
	raw := `{"id":102,"name":"无线鼠标","price":199}`
	var p2 Product
	if err := json.Unmarshal([]byte(raw), &p2); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%+v\n", p2) // {ID:102 Name:无线鼠标 Price:199 Password: secret:}

	// 3. 如果 JSON 里传了成本价，能改掉原来的值吗？
	type ProductInfo struct {
		Product
		Cost float64 `json:"-"`
		note string
	}

	p3 := ProductInfo{Product: p2, Cost: 80, note: "样品"}
	raw = `{"price":169,"cost":100}`
	if err := json.Unmarshal([]byte(raw), &p3); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(p3.Name, p3.Price, p3.Cost) // 无线鼠标 169 80

	data, err = json.Marshal(p3)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data)) // {"id":102,"name":"无线鼠标","price":169}
}
