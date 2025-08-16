package main

import "fmt"
// func test(someFunction func(int) int) {
// 	fmt.Println(someFunction(25))
// }

// func main() {
// 	square := func(x int) int {
// 		return x * x
// 	}
//  test(square)
// }


 func test(x string) func() {
 	return func() {
 		fmt.Println(x)
 	}
 }

 func main() {
  test("Hello from fn!")()
 }

// func main() {
// 	a := func(x int, y int) {
// 		fmt.Println(x + y)
// 	}
// 	a(3,4)
// }