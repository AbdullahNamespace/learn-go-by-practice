// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 119: matrix_min_max.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Matrices & Math | المصفوفات الثنائية والرياضيات
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that builds a predefined 3x3 matrix, prints it, then
// finds and prints both the minimum and the maximum value among all of its
// elements.
//
// العربية:
// اكتب برنامجًا يبني مصفوفة محددة مسبقًا بحجم 3x3، يطبعها، ثم يجد ويطبع
// كلًا من القيمة الدنيا والقيمة العليا بين جميع عناصرها.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  Matrix = [[77 5 12] [22 20 6] [14 3 9]]
// Output: Minimum Number is: 3
//         Max Number is: 77
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Both scans must start from matrix[0][0] as the initial best-so-far, not
//   from 0 or an arbitrary sentinel value | يجب أن يبدأ كلا الفحصين من
//   matrix[0][0] كأفضل قيمة أولية، وليس من 0 أو قيمة حارسة عشوائية
// • Must scan every element — no early exit is possible, since any later
//   element could still be a new min or max | يجب فحص كل عنصر — لا يمكن
//   الخروج المبكر، لأن أي عنصر لاحق قد يكون أدنى أو أعلى قيمة جديدة
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func sampleMatrixForMinMax() [][]int
// func minNumberInMatrix(matrix [][]int) int
// func maxNumberInMatrix(matrix [][]int) int
// func printMatrix(matrix [][]int)
//
// ────────────────────────────────────────────────────────────────────────────
package main

import "fmt"

// ======================
//     INPUT FUNCTIONS
// ======================

func sampleMatrixForMinMax() [][]int {
	return [][]int{{1, 2, 5, 9}, {10, 9090, 19, 10}, {9, 7, 4}}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func minNumberInMatrix(matrix [][]int) int {
	minNumber := matrix[0][0]
	for i := range matrix {
		for j := range matrix[i] {
			if matrix[i][j] < minNumber {
				minNumber = matrix[i][j]
			}
		}
	}
	return minNumber
}

func maxNumberInMatrix(matrix [][]int) int {
	maxNumber := matrix[0][0]
	for i := range matrix {
		for j := range matrix[i] {
			if matrix[i][j] > maxNumber {
				maxNumber = matrix[i][j]
			}
		}
	}
	return maxNumber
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
	matrix := sampleMatrixForMinMax()
	printMatrix(matrix)
	minNumber := minNumberInMatrix(matrix)
	maxNumber := maxNumberInMatrix(matrix)
	fmt.Printf("Minimum Number is: %d\n", minNumber)
	fmt.Printf("Max Number is: %d\n", maxNumber)
}
