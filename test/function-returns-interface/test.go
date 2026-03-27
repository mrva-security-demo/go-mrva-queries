package main

import "fmt"

type Animal interface {
	Sound() string
	Move() string
}

type Dog struct {
	Name  string
	Breed string
}

func (d Dog) Sound() string { //COMPLIANT
	return "Woof!"
}

func (d Dog) Move() string { //COMPLIANT
	return "runs on four legs"
}

func CreateAnimal(name, breed string) Animal { //NON_COMPLIANT
	return Dog{Name: name, Breed: breed}
}

func CreateDog(name, breed string) Dog { //COMPLIANT
	return Dog{Name: name, Breed: breed}
}

func main() {
	animal := CreateAnimal("Rex", "German Shepherd")
	fmt.Printf("Animal: %s, %s\n", animal.Sound(), animal.Move())

	dog := CreateDog("Buddy", "Golden Retriever")
	fmt.Printf("Dog: %s, %s\n", dog.Sound(), dog.Move())

	fmt.Printf("Dog's name is %s and breed is %s\n", dog.Name, dog.Breed)
}
