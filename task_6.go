package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- Arrays ---")
	// Arrays have fixed size and are value types (copy semantics)
	var arr [3]int = [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	arrCopy := arr2 // copies the entire array

	fmt.Println("arr:", arr)
	arrCopy[0] = 99
	fmt.Println("arr2:", arr2)
	fmt.Println("arrCopy (modified):", arrCopy)

	fmt.Println("--- Slices ---")
	var s []int // nil slice
	fmt.Printf("nil slice: %v len=%d cap=%d\n", s, len(s), cap(s))

	// append builds slices dynamically
	s = append(s, 10)
	s = append(s, 20, 30)
	fmt.Printf("s after append: %v len=%d cap=%d\n", s, len(s), cap(s))

	// make with length and capacity
	s2 := make([]int, 2, 4) // len=2, cap=4
	s2[0] = 1
	s2[1] = 2
	fmt.Printf("s2: %v len=%d cap=%d\n", s2, len(s2), cap(s2))

	// slicing and shared underlying array
	sliceA := []int{0, 1, 2, 3, 4}
	a := sliceA[1:4] // elements 1,2,3
	fmt.Println("sliceA:", sliceA)
	fmt.Println("a (slice of sliceA[1:4]):", a)
	// modify through 'a' affects sliceA
	a[0] = 100
	fmt.Println("after a[0]=100 -> sliceA:", sliceA)

	// capacity determines whether append reallocates
	b := sliceA[1:3] // len=2, cap depends on underlying array
	fmt.Printf("b before append: %v len=%d cap=%d\n", b, len(b), cap(b))
	b = append(b, 200) // may modify underlying array if cap allows
	fmt.Printf("b after append 200: %v len=%d cap=%d\n", b, len(b), cap(b))
	fmt.Println("sliceA after append to b:", sliceA)

	// Force reallocation by appending beyond capacity
	c := make([]int, 0, 2)
	c = append(c, 1, 2) // cap==2
	fmt.Printf("c before extra append: %v len=%d cap=%d\n", c, len(c), cap(c))
	c = append(c, 3) // reallocation will occur -> new underlying array
	fmt.Printf("c after append 3: %v len=%d cap=%d\n", c, len(c), cap(c))

	// Copy: creates independent copy of elements
	d := []int{1, 2, 3, 4}
	e := make([]int, len(d))
	copy(e, d) // copy returns number of elements copied
	e[0] = 999
	fmt.Println("d (original):", d)
	fmt.Println("e (copied and modified):", e)

	// Slicing expressions: omit low or high
	full := d[:]  // full slice
	head := d[:2] // first two
	tail := d[2:] // from index 2 to end
	fmt.Println("full:", full, "head:", head, "tail:", tail)

	// Zero-length but non-nil slice
	z := make([]int, 0)
	fmt.Printf("zero-length slice: %v len=%d cap=%d (nil? %t)\n", z, len(z), cap(z), z == nil)

	fmt.Println("--- Arrays vs Slices assignment ---")
	arrA := [3]int{1, 2, 3}
	arrB := arrA
	arrB[0] = -1
	fmt.Println("arrA:", arrA, "arrB:", arrB)

	sliceA2 := []int{1, 2, 3}
	sliceB2 := sliceA2
	sliceB2[0] = -1
	fmt.Println("sliceA2:", sliceA2, "sliceB2:", sliceB2)

	fmt.Println("--- Maps ---")
	// maps are reference types; make or literal creates a map
	m := map[string]int{"alice": 30, "bob": 25}
	fmt.Println("map literal m:", m)

	// add/update
	m["carol"] = 27
	m["alice"] = 31 // update
	fmt.Println("after add/update:", m)

	// retrieve with comma-ok idiom
	if v, ok := m["dan"]; ok {
		fmt.Println("dan ->", v)
	} else {
		fmt.Println("dan not found")
	}

	// delete
	delete(m, "bob")
	fmt.Println("after delete bob:", m)

	// iterate (order is random)
	fmt.Println("iterating map:")
	for k, v := range m {
		fmt.Printf("%s => %d\n", k, v)
	}

	// map with slice values
	mm := map[string][]int{}
	mm["group1"] = append(mm["group1"], 1)
	mm["group1"] = append(mm["group1"], 2)
	fmt.Println("map of slices mm:", mm)

	// practical: build frequency map
	words := []string{"go", "is", "go", "fun", "is"}
	freq := make(map[string]int)
	for _, w := range words {
		freq[w]++
	}
	fmt.Println("word freq:", freq)
}
