// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 118: matrix_intersection.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Matrices & Searching | المصفوفات الثنائية والبحث
// **Difficulty:** Medium | متوسط
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that builds two predefined 3x3 matrices, prints both,
// then finds every number from Matrix1 that also appears somewhere in
// Matrix2 (the "intersection" of their values), collecting the matches into
// a new 1D slice, and finally prints that slice.
//
// العربية:
// اكتب برنامجًا يبني مصفوفتين محددتين مسبقًا بحجم 3x3، يطبع كلتيهما، ثم
// يجد كل رقم من Matrix1 يظهر أيضًا في أي مكان في Matrix2 ("تقاطع" قيمهما)،
// يجمع التطابقات في شريحة أحادية البُعد جديدة، وأخيرًا يطبع تلك الشريحة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  Matrix1 = [[77 5 12] [22 20 1] [1 0 9]]
//         Matrix2 = [[5 80 90] [22 77 1] [10 8 33]]
// Output: Intersected Numbers are: 77 5 22 1 1
//   Why:    77, 5, 22, and 1 (twice) from Matrix1 each appear somewhere
//           in Matrix2
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • A number counts as "intersected" if it appears anywhere in the other
//   matrix, regardless of position | يُحتسب الرقم "متقاطعًا" إذا ظهر في أي
//   مكان في المصفوفة الأخرى، بغض النظر عن الموضع
// • Duplicate values within Matrix1 are each checked and may each appear
//   separately in the result (no de-duplication) | القيم المكررة داخل
//   Matrix1 تُفحص كل واحدة على حدة وقد تظهر منفصلة في النتيجة (بدون إزالة
//   التكرار)
// • Must reuse isNumberInMatrix internally | يجب إعادة استخدام
//   isNumberInMatrix داخليًا
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func matrixA() [][]int
// func matrixB() [][]int
// func isNumberInMatrix(matrix [][]int, number int) bool
// func intersectedNumbers(matrix1, matrix2 [][]int) []int
// func printArray(arr []int)
// func printMatrix(matrix [][]int)
//
// ────────────────────────────────────────────────────────────────────────────
package main

import "fmt"

// ======================
//     INPUT FUNCTIONS
// ======================

func matrixA() [][]int {
	return [][]int{{77, 5, 12}, {22, 20, 1}, {1, 0, 9}}
}

func matrixB() [][]int {
	return [][]int{{5, 80, 90}, {22, 77, 1}, {10, 8, 33}}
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

func intersectedNumbers(matrix1, matrix2 [][]int) []int {
	arr := make([]int, 0)
	for i := range matrix1 {
		for j := range matrix1[i] {
			if isNumberInMatrix(matrix2, matrix1[i][j]) {
				arr = append(arr, matrix1[i][j])
			}
		}
	}
	return arr
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printArray(arr []int) {
	fmt.Printf("%v\n", arr)
}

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
	matrix1 := matrixA()
	matrix2 := matrixB()
	fmt.Println("Matrix : 1")
	printMatrix(matrix1)
	fmt.Println("Matrix : 2")
	printMatrix(matrix2)
	arr := intersectedNumbers(matrix1, matrix2)

	fmt.Println("Array")
	printArray(arr)
}
