// Author: William Provost
// Version: 1.0.0
// Date: 2025-11-24
// Fileoverview: This program prints all the integers between a start and end value.
//               It requires the end value to be larger than the start value.

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	// variable declaration
	var startString string
	var endString string
	var startValue int
	var endValue int

	reader := bufio.NewReader(os.Stdin)

	// get start value
	fmt.Print("Enter Start Value: ")
	startString, _ = reader.ReadString('\n')
	startString = strings.TrimSpace(startString)
	startValue, _ = strconv.Atoi(startString)

	// get end value
	fmt.Print("Enter End Value: ")
	endString, _ = reader.ReadString('\n')
	endString = strings.TrimSpace(endString)
	endValue, _ = strconv.Atoi(endString)

	// validate end value
	for endValue < startValue {
		fmt.Print("Sorry, your ending value must be larger than your starting value. Enter another ending value: ")
		endString, _ = reader.ReadString('\n')
		endString = strings.TrimSpace(endString)
		endValue, _ = strconv.Atoi(endString)
	}

	// print numbers from start to end
	for i := startValue; i <= endValue; i++ {
		fmt.Printf("%d ", i)
	}

	fmt.Println("\nDone.")
}
