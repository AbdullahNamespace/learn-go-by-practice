// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 116: is_sparse_matrix.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Matrices & Math | المصفوفات الثنائية والرياضيات
// **Difficulty:** Medium | متوسط
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that builds a predefined 3x3 matrix containing many zero
// values, prints it, then determines whether the matrix qualifies as
// "sparse" — defined here as having at least half of its total elements
// equal to zero, using ceiling rounding to handle an odd total element
// count — and prints the result.
//
// العربية:
// اكتب برنامجًا يبني مصفوفة محددة مسبقًا بحجم 3x3 تحتوي على كثير من قيم
// الصفر، يطبعها، ثم يحدد ما إذا كانت المصفوفة تستحق وصف "متناثرة" (Sparse)
// — والمُعرَّفة هنا بأن نصف إجمالي عناصرها على الأقل يساوي صفرًا، باستخدام
// تقريب لأعلى (Ceiling) للتعامل مع إجمالي عدد عناصر فردي — ويطبع النتيجة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  Matrix = [[0 0 12] [9 9 1] [0 0 9]] (5 zeros out of 9 elements)
// Output: Yes: It is Sparse
//   Why:    ceil(9/2) = 5, and there are exactly 5 zeros
//
// Example 2:
// Input:  Matrix = [[1 2 3] [4 5 6] [7 8 9]] (0 zeros)
// Output: No: It's NOT Sparse
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func sparseSampleMatrix() [][]int
// func isSparseMatrix(matrix [][]int) bool
// func printMatrix(matrix [][]int)
//
// ────────────────────────────────────────────────────────────────────────────
package main

import "fmt"

// ======================
//     INPUT FUNCTIONS
// ======================

func sparseSampleMatrix() [][]int {
	return [][]int{{1, 0, 0}, {0, 0, 1}, {1, 0, 0}}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func isSparseMatrix(matrix [][]int) bool {
	zero := 0
	total := 0
	for i := range matrix {
		for j := range matrix[i] {
			total++
			if matrix[i][j] == 0 {
				zero++
			}
		}
	}
	return zero > total-zero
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
	matrix := sparseSampleMatrix()
	printMatrix(matrix)
	if isSparseMatrix(matrix) {
		fmt.Println("Yes: It is Sparse")
	} else {
		fmt.Println("No: It's NOT Sparse")
	}
}
