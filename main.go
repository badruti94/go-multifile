package main

import "go-multifile/helper"

func main() {
	u := helper.User{Name: "Andi", Age: 25}
	helper.PrintIdentity(&u)
}
