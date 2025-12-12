/*
	* Author: Zachary Fowler
	* Version: 1.0.0
	* Date: 2025-12-9
	* This file calculates the sum of integers inside and outside a given range
	*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
		// assign variables
		var insideSum = 0
		var outsideSum = 0
		var numInput = 0

		// INPUT
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter an integer for the start of the range: ")
		startInput, _ := reader.ReadString('\n')
		startInput = strings.TrimSpace(startInput)
		firstNum, _ := strconv.Atoi(startInput)

		fmt.Print("Enter an integer for the end of the range: ")
		endInput, _ := reader.ReadString('\n')
		endInput = strings.TrimSpace(endInput)
		secondNum, _ := strconv.Atoi(endInput)

		fmt.Println("\nEnter integers (0 to end):")

		// request for integers 
		for {
			fmt.Print("Enter an integer or 0 to end: ")
			inputStr, _ := reader.ReadString('\n')
			inputStr = strings.TrimSpace(inputStr)
			numInput, _ = strconv.Atoi(inputStr)

			if numInput == 0 {
				break
			}

			if numInput >= firstNum && numInput <= secondNum {
				insideSum += numInput
			} else {
				outsideSum += numInput
			}
		}

		// Output
		fmt.Printf("The sum of integers inside the range is %d\n", insideSum)
		fmt.Printf("The sum of integers outside the range is %d\n", outsideSum)
		fmt.Println("\nDone.")
}