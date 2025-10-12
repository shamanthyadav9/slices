package main

import "fmt"

func main() {
	s := []int{1, 2, 3} //given set of slice
	fmt.Println(s)

	//append function adding new elements to slice

	s = append(s, 4, 5)
	fmt.Println("after append", s)

	//removing the elements from slice

	s = append(s[:2], s[3:]...)
	fmt.Println("after removing", s)

	//modifying the elements

	s[2] = 28
	fmt.Println("after modifying", s)

	//printing the length and capacity of slice

	fmt.Println("length of slice", len(s))
	fmt.Println("capacity of slice", cap(s))

}
