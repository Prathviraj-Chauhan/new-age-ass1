package main

import (
	"fmt"
	"runtime"
)

// incrementInt receives a pointer to an int and increments the pointed value.
func incrementInt(p *int) {
	if p == nil {
		fmt.Println("incrementInt: got nil pointer")
		return
	}
	*p++
}

// setToZero demonstrates receiving a pointer and mutating the underlying value.
func setToZero(p *int) {
	if p != nil {
		*p = 0
	}
}

type Counter struct {
	Val int
}

// Inc is a method with pointer receiver so it mutates the struct instance.
func (c *Counter) Inc() {
	c.Val++
}

func main() {
	fmt.Println("--- Pointers demo ---")

	// Basic pointer usage
	v := 10
	fmt.Println("v initial:", v)
	fmt.Printf("address of v: %p\n", &v)

	p := &v // p is *int
	fmt.Printf("p (address)=%p type=%T, *p=%d\n", p, p, *p)

	// Modify via pointer
	*p = 20
	fmt.Println("v after *p=20:", v)

	// Pass pointer to function
	incrementInt(p)
	fmt.Println("v after incrementInt(&v):", v)

	// Passing nil pointer
	var nilPtr *int
	incrementInt(nilPtr) // function handles nil

	// setToZero via pointer
	setToZero(&v)
	fmt.Println("v after setToZero(&v):", v)

	// Using new(T)
	pn := new(int) // pn is *int and points to zero-initialized int on heap or stack depending on escape analysis
	fmt.Printf("pn=%p *pn=%d\n", pn, *pn)
	*pn = 7
	fmt.Println("*pn after set=7:", *pn)

	// Pointers to structs and methods
	c := &Counter{Val: 5}
	fmt.Printf("Counter address: %p value: %+v\n", c, c)
	c.Inc()
	fmt.Println("Counter after Inc():", c.Val)

	// Copying pointer and observing same underlying memory
	c2 := c
	c2.Inc()
	fmt.Println("c and c2 refer to same object, c.Val:", c.Val)

	// Demonstrate pointer equality
	fmt.Println("c == c2?", c == c2)

	// Show that taking address of loop variable is a classic pitfall
	fmt.Println("-- loop address pitfall demo --")
	people := []Counter{{Val: 1}, {Val: 2}, {Val: 3}}
	ptrs := make([]*Counter, 0, len(people))
	for i := range people {
		// correct: take address of the slice element
		ptrs = append(ptrs, &people[i])
	}
	for _, pc := range ptrs {
		fmt.Printf("ptr to person: %p value:%+v\n", pc, pc)
	}

	// runtime: print number of goroutines just to show runtime package usage
	fmt.Println("NumGoroutine:", runtime.NumGoroutine())
}
