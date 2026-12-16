package main

import "fmt"

func main() {
	fmt.Println("Hello world")
	fmt.Println()

	fmt.Println("FizzBuzz of 10")
	result, _ := fizzbuzz(10)
	fmt.Println(result)
	fmt.Println()

	fmt.Println("TwoSum")
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9)) // [0 1] <nil>
	fmt.Println(twoSum([]int{3, 3}, 6))         // [0 1] <nil>
	fmt.Println(twoSum([]int{3}, 6))
	fmt.Println()

	fmt.Println("isPalindrome")
	fmt.Println(isPalindrome("!!"))                             // true  (your version panics)
	fmt.Println(isPalindrome(",."))                             // true  (your version panics)
	fmt.Println(isPalindrome("A man, a plan, a canal: Panama")) // true  (your version returns false)
	fmt.Println(isPalindrome("race a car"))                     // false
}
