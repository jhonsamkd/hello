package main

import (
	"fmt"
	"example/user/hello/morestrings"
	"github.com/google/go-cmp/cmp"
)

func main() {
	fmt.Println("Hello, 世界！")
	fmt.Println("================Using cmp.Diff to compare strings================")
	fmt.Println(cmp.Diff("Hello, 世界！", "Hello go"))
	fmt.Println("================Trying morestrings.ReverseRunes to reverse string================")
	fmt.Println(morestrings.ReverseRunes("Hello, 世界！"))

}