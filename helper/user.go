package helper

import (
	"fmt"
	"strconv"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func PrintIdentity(u *User) {
	fmt.Println("Nama = " + u.Name + "\n" + "Umur = " + strconv.Itoa(u.Age))
}
