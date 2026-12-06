// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 121: fibonacci_sequence_iterative.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Numbers & Loops | الأرقام والحلقات
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that computes the first N numbers of the Fibonacci
// sequence using an iterative loop (each number is the sum of the two
// numbers before it, starting from 1, 1), and prints the resulting sequence.
//
// العربية:
// اكتب برنامجًا يحسب أول N رقم من متسلسلة فيبوناتشي باستخدام حلقة تكرارية
// (كل رقم هو مجموع الرقمين السابقين له، بدءًا من 1، 1)، ويطبع المتسلسلة
// الناتجة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  N = 10
// Output: 1 1 2 3 5 8 13 21 34 55
//
// Example 2 (Edge Case):
// Input:  N = 1
// Output: 1
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • N must be a positive integer (>= 1) | N يجب أن يكون عددًا صحيحًا موجبًا (>= 1)
// • The sequence starts with two 1s | تبدأ المتسلسلة برقمين 1، 1
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readNumber(prompt string) int
// func fibonacciSequence(n int) []int
// func printArray(arr []int)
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
	fmt.Printf("X Error: %s\n", prompt)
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
//   PROCESSING FUNCTIONS
// ======================

func fibonacciSequence(n int) []int {
	if n <= 0 {
		return nil
	}

	var seq = make([]int, n)
	a, b := 1, 1

	for i := 0; i < n; i++ {
		seq[i] = a
		a, b = b, b+a
	}

	return seq
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printArray(arr []int) {
	for i := range arr {
		fmt.Printf("%d\t", arr[i])
	}
	fmt.Println()
}

// ======================
//         MAIN
// ======================

func main() {
	printArray(fibonacciSequence(readPositiveNumber("please enter number")))
}
