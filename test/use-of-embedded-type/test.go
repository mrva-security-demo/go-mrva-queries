package main

import "fmt"

type Foo struct {
	Bar int
}

type Baz struct {
	Foo                 //NON_COMPLIANT
	AnotherField string //COMPLIANT
}

func main() {
	b := Baz{Foo: Foo{Bar: 42}, AnotherField: "example"}
	fmt.Println(b.Bar)
	fmt.Println(b.AnotherField)
}
