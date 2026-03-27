package main

import "fmt"

func printAny(item any) { //NON_COMPLIANT
	fmt.Printf("Value: %v (Type: %T)\n", item, item)
}

func getAny(i int) any { //NON_COMPLIANT
	switch i {
	case 0:
		return 42
	case 1:
		return "hello"
	case 2:
		return true
	default:
		return struct{ Name string }{"Anonymous"}
	}
}

func extractValue(item any) { //NON_COMPLIANT
	switch v := item.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %q\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

func main() {
	var x any = "Go programming" //NON_COMPLIANT
	var y any = 100              //NON_COMPLIANT

	printAny(x)
	printAny(y)

	items := []any{42, "world", true, 3.14} //NON_COMPLIANT
	for _, item := range items {
		extractValue(item)
	}

	data := map[string]any{ //NON_COMPLIANT
		"name":    "John",
		"age":     30,
		"active":  true,
		"hobbies": []string{"coding", "reading"},
	}

	fmt.Println("\nMap with any values:")
	for k, v := range data {
		fmt.Printf("%s: %v\n", k, v)
	}

	for i := 0; i < 4; i++ {
		result := getAny(i)
		fmt.Printf("getAny(%d) returned: %v (%T)\n", i, result, result)
	}
}
