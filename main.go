package main

import "fmt"

// Перевертає рядок
func ReverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Обчислює суму чисел від 0 до n-1
func TrivialLongFunction(n int) int {
	sum := 0
	for i := 0; i < n; i++ {
		sum += i
	}
	return sum
}

func main() {
	fmt.Println("Reverse:", ReverseString("hello"))
	fmt.Println("Sum:", TrivialLongFunction(10))
}
