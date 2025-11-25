package main

import (
	"fmt"
	"strings"
	"time"
)

// printType shows a practical type switch: behaves differently depending on the concrete type.
func printType(v interface{}) {
	switch t := v.(type) {
	case int:
		fmt.Printf("value %v is int\n", t)
	case string:
		fmt.Printf("value %q is string (len=%d)\n", t, len(t))
	case []int:
		fmt.Printf("slice of ints %v (len=%d)\n", t, len(t))
	default:
		fmt.Printf("unknown type %T with value %v\n", t, t)
	}
}

func main() {
	fmt.Println("--- if examples ---")

	// if with short statement: check slice length
	s := []int{10, 20, 30}
	if n := len(s); n == 0 {
		fmt.Println("slice is empty")
	} else if n < 3 {
		fmt.Println("small slice of length", n)
	} else {
		fmt.Println("slice length >= 3, length:", n)
	}

	// simple if (no short statement)
	x := -5
	if x < 0 {
		fmt.Println("x is negative")
	}

	fmt.Println("--- for loops ---")

	// traditional C-style for
tloop:
	for i := 0; i < 5; i++ {
		if i == 3 {
			fmt.Println("breaking at", i)
			break tloop // labeled break (uncommon but available)
		}
		fmt.Println("i =", i)
	}

	// for as while
	j := 0
	for j < 3 {
		fmt.Println("while-like j =", j)
		j++
	}

	// infinite loop with break
	k := 0
	for {
		k++
		if k > 2 {
			fmt.Println("breaking infinite loop at k=", k)
			break
		}
	}

	fmt.Println("--- range examples ---")

	// range over slice
	fruits := []string{"apple", "banana", "cherry"}
	for i, v := range fruits {
		fmt.Printf("fruits[%d]=%s\n", i, v)
	}

	// range over map (iteration order is random)
	m := map[string]int{"alice": 30, "bob": 25}
	for name, age := range m {
		fmt.Printf("%s -> %d\n", name, age)
	}

	// range over string (shows rune handling)
	msg := "Hi, ☺"
	for i, r := range msg {
		fmt.Printf("index=%d rune=%q code=%U\n", i, r, r)
	}

	// ignore index
	sum := 0
	nums := []int{1, 2, 3, 4}
	for _, v := range nums {
		sum += v
	}
	fmt.Println("sum of nums =", sum)

	// range over channel (practical producer/consumer)
	ch := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
			time.Sleep(50 * time.Millisecond)
		}
		close(ch)
	}()

	for v := range ch {
		fmt.Println("received from channel:", v)
	}

	fmt.Println("--- switch examples ---")

	// value switch
	n := 2
	switch n {
	case 1:
		fmt.Println("one")
	case 2, 3:
		fmt.Println("two or three")
	default:
		fmt.Println("other")
	}

	// switch with no expression (like if/elseif ladder)
	word := "go"
	switch {
	case strings.HasPrefix(word, "g"):
		fmt.Println("starts with g")
	case strings.Contains(word, "o"):
		fmt.Println("contains o")
	default:
		fmt.Println("no match")
	}

	// type switch via helper function
	printType(42)
	printType("hello")
	printType([]int{1, 2, 3})
	printType(3.14)

	fmt.Println("--- practical: filtering using for+if ---")

	// filter: build a new slice with even numbers only
	nums2 := []int{1, 2, 3, 4, 5, 6}
	evens := make([]int, 0, len(nums2))
	for _, v := range nums2 {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	fmt.Println("evens:", evens)

	// nested loops example: matrix sum
	matrix := [][]int{{1, 2}, {3, 4}}
	total := 0
	for i := range matrix {
		for j := range matrix[i] {
			total += matrix[i][j]
		}
	}
	fmt.Println("matrix total =", total)
}
