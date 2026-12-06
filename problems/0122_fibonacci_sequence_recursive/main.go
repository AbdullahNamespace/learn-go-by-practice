// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 122: fibonacci_sequence_recursive.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Numbers & Recursion | الأرقام والعودية
// **Difficulty:** Medium | متوسط
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that computes the first N numbers of the Fibonacci
// sequence using recursion instead of a loop, and prints the resulting
// sequence.
//
// العربية:
// اكتب برنامجًا يحسب أول N رقم من متسلسلة فيبوناتشي باستخدام العودية
// (Recursion) بدلاً من حلقة تكرارية، ويطبع المتسلسلة الناتجة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  N = 10
// Output: 1 1 2 3 5 8 13 21 34 55
//   Why:    Same result as Problem 121, computed via recursion instead
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • N must be a positive integer (>= 1) | N يجب أن يكون عددًا صحيحًا موجبًا
// • Must use recursion, not an iterative loop | يجب استخدام العودية، وليس حلقة تكرارية
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readNumber(prompt string) int
//
// ────────────────────────────────────────────────────────────────────────────

package main

import (
	"fmt"
	"strconv"
)

// ======================
//   UTILITY
// ======================

func printError(prompt string) {
	fmt.Printf("X Error : %s\n", prompt)
}

// ======================
//     INPUT FUNCTIONS
// ======================

func readString(prompt string) (string, error) {
	fmt.Printf("%s : ", prompt)

	var input string

	_, err := fmt.Scan(&input)

	if err != nil {
		return "", err
	}

	return input, nil
}

func readNumber(prompt string) int {
	for {
		input, err := readString(prompt)

		if err != nil {
			printError("Invalid input please enter again!")
			continue
		}

		number, err := strconv.Atoi(input)

		if err != nil {
			printError("Invalid input please enter a valid number!")
			continue
		}

		return number
	}
}

func readPositiveNumber(prompt string) int {
	for {
		input := readNumber(prompt)
		if input >= 1 {
			return input
		}

		printError("Invalid input please enter a positive number!")
	}
}

// ======================
//  PROCESSING FUNCTIONS
// ======================

func fibonacciRecursive(n int) []int {
	if n <= 0 {
		return nil
	}

	seq := make([]int, 0, n)
	return fibAccumulate(seq, 1, 1, n)
}

func fibAccumulate(seq []int, a, b, remaining int) []int {
	if remaining == 0 {
		return seq
	}

	seq = append(seq, a)
	return fibAccumulate(seq, b, a+b, remaining-1)
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printArray(arr []int) {
	for _, value := range arr {
		fmt.Printf("%d\t", value)
	}

	fmt.Println()
}

// ======================
//         MAIN
// ======================

func main() {
	n := readPositiveNumber("Please enter N")
	printArray(fibonacciRecursive(n))
}
