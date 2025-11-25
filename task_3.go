package main

import (
	"fmt"
	"strconv"
)

func main() {
	// 1) Constants
	const Pi = 3.14159       // untyped constant (gets a default type when used)
	const MaxUsers int = 100 // typed constant

	// 2) Variable declarations
	var a int      // zero value for int is 0
	var b int = 42 // explicit type and initialization
	c := 3.14      // short declaration; type inferred as float64

	// Multiple declaration
	var x, y, z = "hello", true, 7 // x:string, y:bool, z:int inferred

	// Typed short declaration
	d := int64(1234567890)

	// 3) Basic data types and printing types
	fmt.Println("Constants: Pi=", Pi, "MaxUsers=", MaxUsers)
	fmt.Printf("a (zero int) = %v, type=%T\n", a, a)
	fmt.Printf("b = %v, type=%T\n", b, b)
	fmt.Printf("c = %v, type=%T\n", c, c)
	fmt.Printf("x = %v, type=%T\n", x, x)
	fmt.Printf("y = %v, type=%T\n", y, y)
	fmt.Printf("z = %v, type=%T\n", z, z)
	fmt.Printf("d = %v, type=%T\n", d, d)

	// 4) Type conversions
	// Numeric conversions must be explicit
	var i int = 10
	var f float64 = 2.5
	// i + f is invalid; convert i to float64 first
	sum := float64(i) + f
	fmt.Printf("sum (float64): %v, type=%T\n", sum, sum)

	// Convert float64 to int (truncates toward zero)
	trunc := int(f)
	fmt.Printf("truncating 2.5 to int => %v, type=%T\n", trunc, trunc)

	// Converting numbers to strings
	num := 123
	numStr := strconv.Itoa(num) // integer -> string
	fmt.Printf("numStr: %q, type=%T\n", numStr, numStr)

	// Converting string to number (with error handling)
	s := "45"
	if n, err := strconv.Atoi(s); err == nil {
		fmt.Printf("string %q -> int %d (type %T)\n", s, n, n)
	} else {
		fmt.Println("conversion error:", err)
	}

	// Convert float to string using FormatFloat
	fval := 3.14159
	fStr := strconv.FormatFloat(fval, 'f', 4, 64) // format with 4 decimals
	fmt.Printf("float %v -> string %q\n", fval, fStr)

	// Runes and bytes
	ch := 'A'        // rune literal (alias for int32)
	bch := byte('A') // byte (alias for uint8)
	fmt.Printf("ch=%v type=%T, bch=%v type=%T\n", ch, ch, bch, bch)

	// 5) Zero values summary (compact)
	var s1 string
	var p *int
	var m map[string]int
	fmt.Printf("zero values -> string:%q, pointer:%v, map:%v\n", s1, p, m)

	// 6) Example: using untyped constants in expressions
	area := Pi * (2.0 * 2.0) // Pi is untyped constant; used as float64 here
	fmt.Printf("area of circle radius 2 = %v (type %T)\n", area, area)

	// 7) Demonstrate that converting between integer types is explicit
	var small int8 = 10
	var large int16 = int16(small) // must convert explicitly
	fmt.Printf("small: %v (%T), large: %v (%T)\n", small, small, large, large)
}
