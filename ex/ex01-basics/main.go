package main

import "fmt"

// ==============================================
// 練習 1：Go 基礎語法
// 目標：熟悉變數、函式、struct、slice、map、error
// 完成所有標記 TODO 的地方
// 執行方式：go run ex01-basics/main.go
// ==============================================

// TODO 1: 定義一個 User struct，包含以下欄位：
type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

//   - ID   int
//   - Name string
//   - Email string
//   - Age  int

// TODO 2: 幫 User 加一個方法 Greet()，回傳 "你好，我是 {Name}"
func (u User) Greet() string {
	fmt.Printf("Greet 方法被呼叫，使用者名稱: %s\n", u.Name) // 這行是為了測試方法是否被呼叫，可以刪除
	return fmt.Sprintf("你好，我是 %s", u.Name)
}

// TODO 3: 寫一個函式 createUser，接收 name, email, age，回傳 User
// func createUser(name string, email string, age int) User
func createUser(name string, email string, age int) User {
	return User{}
}

// TODO 4: 寫一個函式 findUserByName，從 []User 中找出指定名稱的 User
// 如果找不到，回傳 error
// func findUserByName(users []User, name string) (User, error)
func findUserByName(users []User, name string) (User, error) {
	for _, u := range users {
		if u.Name == name {
			return u, nil
		}
	}
	return User{}, fmt.Errorf("找不到名稱為 %s 的使用者", name)
}

// TODO 5: 寫一個函式 groupByAge，接收 []User，回傳 map[int][]User
// 把相同年齡的 User 分到同一組
// func groupByAge(users []User) map[int][]User
func groupByAge(user []User) map[int][]User {
	var groups map[int][]User = make(map[int][]User)
	for _, u := range user {
		groups[u.Age] = append(groups[u.Age], u)
	}
	return groups
}

func main() {
	// 測試你寫的程式碼

	// 建立使用者
	u1 := createUser("小明", "ming@example.com", 25)
	u2 := createUser("小華", "hua@example.com", 30)
	u3 := createUser("小美", "mei@example.com", 25)

	// 測試 Greet
	fmt.Println(u1.Greet()) // 預期輸出：你好，我是 小明

	// 測試 findUserByName
	users := []User{u1, u2, u3}
	found, err := findUserByName(users, "小華")
	if err != nil {
	    fmt.Println("錯誤:", err)
	} else {
	    fmt.Printf("找到: %+v\n", found)
	}

	// 測試找不到的情況
	_, err = findUserByName(users, "小龍")
	if err != nil {
	    fmt.Println("預期錯誤:", err)
	}

	// 測試 groupByAge
	groups := groupByAge(users)
	for age, group := range groups {
	    fmt.Printf("年齡 %d: ", age)
	    for _, u := range group {
	        fmt.Printf("%s ", u.Name)
	    }
	    fmt.Println()
	}

	fmt.Println("完成所有 TODO 後，取消上方註解來測試！")
}
