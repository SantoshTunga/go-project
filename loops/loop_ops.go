package loops

import (
	"fmt"
	"strconv"
)

func CheckLoops() {
	var a [5]int
	fmt.Println(" print the array : ", a)
	for i := range a {
		a[i] = i
	}
	fmt.Println(" print the array after loop : ", a)

	// slice
	var empNames []string
	for i := range 10 {
		empNames = append(empNames, "name-"+strconv.Itoa(i))
	}
	fmt.Println(" print the slice after loop : ", empNames)
}
