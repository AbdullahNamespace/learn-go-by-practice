// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 120: matrix_row_palindrome.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Matrices & Logic | المصفوفات الثنائية والمنطق
// **Difficulty:** Medium | متوسط
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that builds a predefined 3x3 matrix where every row is
// individually a palindrome, prints it, then checks whether every single
// row of the matrix reads the same left-to-right as right-to-left, and
// prints the overall result.
//
// العربية:
// اكتب برنامجًا يبني مصفوفة محددة مسبقًا بحجم 3x3 يكون فيها كل صف متناظرًا
// (Palindrome) بمفرده، يطبعها، ثم يتحقق مما إذا كان كل صف في المصفوفة
// يُقرأ بنفس الطريقة من اليسار لليمين ومن اليمين لليسار، ويطبع النتيجة
// الإجمالية.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  Matrix = [[1 2 1] [5 5 5] [7 3 7]]
// Output: Yes: Matrix is Palindrome (row-wise)
//   Why:    Row 0 (1,2,1), Row 1 (5,5,5), and Row 2 (7,3,7) each read the
//           same forward and backward
//
// Example 2:
// Input:  Matrix = [[1 2 3] [5 5 5] [7 3 7]]
// Output: No: Matrix is NOT Palindrome (row-wise)
//   Why:    Row 0 (1,2,3) does not equal its own reversal (3,2,1)
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Checks each row independently; the matrix only qualifies if every
//   single row is itself a palindrome | يفحص كل صف بشكل مستقل؛ المصفوفة
//   تُعتبر متناظرة فقط إذا كان كل صف فيها متناظرًا بمفرده
// • This is NOT a check of the whole matrix reading the same forward and
//   backward — only row-level symmetry is verified | هذا ليس فحصًا
//   للمصفوفة كاملة قراءةً للأمام وللخلف — فقط التناظر على مستوى الصف يُتحقق منه
// • Must exit as soon as any row fails its palindrome check (early exit) |
//   يجب الخروج فور فشل أي صف في فحص التناظر (خروج مبكر)
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func rowPalindromeMatrix() [][]int
// func isRowPalindromeMatrix(matrix [][]int) bool
// func printMatrix(matrix [][]int)
//
// ────────────────────────────────────────────────────────────────────────────
package main

import "fmt"

// ======================
//     INPUT FUNCTIONS
// ======================

func rowPalindromeMatrix() [][]int {
	return [][]int{{1, 2, 1}, {3, 2, 3}, {9, 1, 9}}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func isRowPalindromeMatrix(matrix [][]int) bool {
	for i := range matrix {
		length := len(matrix[i])
		middleNumber := length / 2
		for j := range middleNumber {
			if matrix[i][j] != matrix[i][length-j-1] {
				return false
			}
		}
	}
	return true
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
	matrix := rowPalindromeMatrix()
	printMatrix(matrix)
	if isRowPalindromeMatrix(matrix) {
		fmt.Println("Yes: Matrix is Palindrome (row-wise)")
	} else {
		fmt.Println("No: Matrix is NOT Palindrome (row-wise)")
	}
}
