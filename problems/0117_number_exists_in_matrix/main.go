// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 117: number_exists_in_matrix.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Matrices & Searching | المصفوفات الثنائية والبحث
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that builds a predefined 3x3 matrix, prints it, asks the
// user for a number, then determines whether it exists anywhere in the
// matrix using two different approaches for comparison: a "count-based"
// check (does countNumberInMatrix return a count greater than 0) and a
// dedicated early-exit boolean search. Both results should be printed.
//
// العربية:
// اكتب برنامجًا يبني مصفوفة محددة مسبقًا بحجم 3x3، يطبعها، يسأل المستخدم
// عن رقم، ثم يحدد ما إذا كان موجودًا في أي مكان في المصفوفة باستخدام
// نهجين مختلفين للمقارنة: فحص "قائم على العد" (هل تُرجع countNumberInMatrix
// عددًا أكبر من 0) وبحث منطقي مخصص بخروج مبكر. يجب طباعة كلتا النتيجتين.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  Matrix = [[77 5 12] [22 20 1] [1 0 9]], number = 20
// Output: Yes it is there. (count-based)
//         Yes it is there. (early-exit)
//
// Example 2:
// Input:  Matrix = [[77 5 12] [22 20 1] [1 0 9]], number = 99
// Output: No: It's NOT there. (count-based)
//         No: It's NOT there. (early-exit)
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • The count-based check and the early-exit check must agree on every
//   input | يجب أن يتفق الفحص القائم على العد وفحص الخروج المبكر في كل
//   المدخلات
// • readNumber must validate input (reuse the same validated reader as
//   Problem 115) | يجب أن تتحقق readNumber من الإدخال (إعادة استخدام نفس
//   القارئ المُتحقق منه من المسألة 115)
// • isNumberInMatrix must exit as soon as the first match is found | يجب
//   أن تخرج isNumberInMatrix فور العثور على أول تطابق
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readNumber(prompt string) int
// func searchableMatrix() [][]int
// func isNumberInMatrix(matrix [][]int, number int) bool
// func printMatrix(matrix [][]int)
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

func searchableMatrix() [][]int {
	return [][]int{{1, 2, 3}, {4, 3, 5}, {1, 3, 5}}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func isNumberInMatrix(matrix [][]int, number int) bool {
	for i := range matrix {
		for j := range matrix[i] {
			if matrix[i][j] == number {
				return true
			}
		}
	}
	return false
}

func countNumberInMatrix(matrix [][]int, number int) int {
	count := 0
	for i := range matrix {
		for j := range matrix[i] {
			if matrix[i][j] == number {
				count++
			}
		}
	}
	return count
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printMatrix(matrix [][]int) {
	for i := range matrix {
		for j := range matrix[i] {
			fmt.Printf("%d\t", matrix[i][j])
		}
		fmt.Println()
	}
}

// ======================
//         MAIN
// ======================

func main() {
	matrix := searchableMatrix()
	printMatrix(matrix)
	numberToSearch := readNumber("Please enter number")

	if isNumberInMatrix(matrix, numberToSearch) {
		fmt.Println("Yes it is there. (early-exit)")
	} else {
		fmt.Println("No: It's NOT there. (early-exit)")
	}

	if countNumberInMatrix(matrix, numberToSearch) > 0 {
		fmt.Println("Yes it is there. (count-based)")
	} else {
		fmt.Println("No: It's NOT there. (count-based)")
	}
}
