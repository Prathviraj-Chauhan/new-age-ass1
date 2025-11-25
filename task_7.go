package main

import (
	"fmt"
)

// Person demonstrates an exported struct with an exported field (Name)
// and an unexported field (age) to show encapsulation.
type Person struct {
	Name string // exported
	age  int    // unexported: outside packages cannot access directly
}

// NewPerson is a constructor function that returns a pointer to a Person.
// It enforces that age cannot be negative here (simple validation).
func NewPerson(name string, age int) *Person {
	if age < 0 {
		age = 0
	}
	return &Person{Name: name, age: age}
}

// Age is a getter that exposes the unexported age field safely.
func (p *Person) Age() int {
	return p.age
}

// HaveBirthday increments the person's age. Pointer receiver required to mutate state.
func (p *Person) HaveBirthday() {
	p.age++
}

// Greet demonstrates a method with a value receiver. It does not modify the receiver.
func (p Person) Greet() string {
	return fmt.Sprintf("Hello, my name is %s.", p.Name)
}

// SetName demonstrates modifying an exported field via a pointer receiver.
func (p *Person) SetName(newName string) {
	p.Name = newName
}

// String implements the fmt.Stringer interface for pretty printing.
func (p Person) String() string {
	return fmt.Sprintf("Person{Name: %q, age: %d}", p.Name, p.age)
}

func main() {
	fmt.Println("--- Structs and methods demo ---")

	// Create using composite literal (value)
	p1 := Person{Name: "Alice", age: 30}
	fmt.Println("p1 (value literal):", p1)
	fmt.Println(p1.Greet())
	// p1.HaveBirthday() // would compile, but HaveBirthday has pointer receiver; calling on value will take address automatically when addressable
	p1.HaveBirthday()
	fmt.Println("p1 after HaveBirthday():", p1)

	// Create using constructor (returns *Person)
	p2 := NewPerson("Bob", 25)
	fmt.Println("p2 (constructed):", p2)
	fmt.Println(p2.Greet())
	// pointer receiver modifies underlying object
	p2.HaveBirthday()
	fmt.Println("p2 after HaveBirthday():", p2)

	// Show encapsulation: can't access p2.age from another package, but Age() exposes it safely
	fmt.Printf("p2 age via Age(): %d\n", p2.Age())

	// Demonstrate pointer vs value receiver behavior
	p3 := NewPerson("Carol", 40)
	// value copy
	p3Copy := *p3
	p3Copy.SetName("CarolCopy") // modifies the copy only
	fmt.Println("p3:", p3)
	fmt.Println("p3Copy (modified copy):", p3Copy)

	// Using a slice of Persons
	people := []Person{
		{Name: "Dave", age: 20},
		{Name: "Eve", age: 22},
	}
	// Note: when iterating with range, the iteration variable is a copy.
	// To modify the original elements via pointer receivers, iterate by index.
	for i := range people {
		people[i].HaveBirthday() // modifies the element in the slice
	}
	fmt.Println("people after HaveBirthday on each element:")
	for _, pp := range people {
		fmt.Println(pp)
	}

	// If you iterate with `for _, v := range people`, v is a copy; calling pointer receiver on it wouldn't modify the slice element.
	for _, v := range people {
		v.SetName(v.Name + "_copy") // modifies the copy
	}
	fmt.Println("people after attempt to SetName on copy (no change expected):")
	for _, pp := range people {
		fmt.Println(pp)
	}

	// To modify slice elements with methods, take pointer to element
	for i := range people {
		(&people[i]).SetName(people[i].Name + "_updated")
	}
	fmt.Println("people after updating names via pointer to elements:")
	for _, pp := range people {
		fmt.Println(pp)
	}

	// Demonstrate maps with struct pointers
	m := map[string]*Person{}
	m["manager"] = NewPerson("Manager", 45)
	m["intern"] = &Person{Name: "Intern", age: 21}
	// update via pointer
	m["intern"].HaveBirthday()
	fmt.Println("map of *Person:")
	for k, v := range m {
		fmt.Printf("%s => %s (age=%d)\n", k, v.Name, v.Age())
	}
}
