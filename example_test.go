package namefully_test

import (
	"fmt"

	namefully "github.com/ralflorent/namefully-go"
)

func ExampleNew() {
	n, _ := namefully.New("John Smith")
	fmt.Println(n.Full())
	// Output: John Smith
}

func ExampleNew_withMiddleName() {
	n, _ := namefully.New("John Ben Smith")
	fmt.Println(n.Full())
	fmt.Println(n.Middle())
	// Output:
	// John Ben Smith
	// Ben
}

func ExampleNew_fromSlice() {
	n, _ := namefully.New([]string{"John", "Smith"})
	fmt.Println(n.Full())
	// Output: John Smith
}

func ExampleNew_fromNames() {
	first := namefully.Name{Value: "John", Type: namefully.FirstType}
	last := namefully.Name{Value: "Smith", Type: namefully.LastType}
	n, _ := namefully.New([]namefully.Name{first, last})
	fmt.Println(n.Full())
	// Output: John Smith
}

func ExampleNew_withOptions() {
	n, _ := namefully.New("Smith John", namefully.WithOrder(namefully.ByLastName))
	fmt.Println(n.First())
	fmt.Println(n.Last())
	// Output:
	// John
	// Smith
}

func ExampleNamefully_Format() {
	n, _ := namefully.New("John Ben Smith")
	s, _ := n.Format("L, f m")
	fmt.Println(s)
	// Output: SMITH, John Ben
}

func ExampleNamefully_Initials() {
	n, _ := namefully.New("John Ben Smith")
	fmt.Println(n.Initials())
	// Output: [J B S]
}

func ExampleNamefully_Shorten() {
	n, _ := namefully.New("John Ben Smith")
	fmt.Println(n.Shorten())
	// Output: John Smith
}

func ExampleTryParse() {
	n, _ := namefully.TryParse("John Smith")
	fmt.Println(n.Full())
	// Output: John Smith
}

func ExampleNewBuilder() {
	first := namefully.Name{Value: "John", Type: namefully.FirstType}
	last := namefully.Name{Value: "Smith", Type: namefully.LastType}
	b := namefully.NewBuilder()
	b.Add(first, last)
	n, _ := b.Build()
	fmt.Println(n.Full())
	// Output: John Smith
}
