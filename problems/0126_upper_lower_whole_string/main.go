// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 126: upper_lower_whole_string.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Strings | النصوص
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that reads a line of text from the user, converts the
// entire string to uppercase and prints it, then converts the (original)
// string to lowercase and prints that as well.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يحوّل النص بأكمله إلى أحرف
// كبيرة ويطبعه، ثم يحوّل النص (الأصلي) إلى أحرف صغيرة ويطبع ذلك أيضًا.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Welcome To Go"
// Output: String after Upper: WELCOME TO GO
//         String after Lower: welcome to go
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Both conversions must operate on the original input string, not on
//   each other's output | يجب أن يعمل كلا التحويلين على نص الإدخال الأصلي،
//   وليس على مخرجات أحدهما الآخر
// • Non-letter characters (digits, punctuation, spaces) remain unchanged |
//   الأحرف غير الأبجدية (أرقام، علامات ترقيم، مسافات) تبقى دون تغيير
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) (string, err)
// func toUpperString(s string) string
// func toLowerString(s string) string
//
// ────────────────────────────────────────────────────────────────────────────
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ======================
//   UTILITY
// ======================

func printError(prompt string) {
	fmt.Printf("X Error :%s\n", prompt)
}

// ======================
//     INPUT FUNCTIONS
// ======================

func readString(prompt string) (string, error) {
	fmt.Printf("%s :", prompt)

	reader := bufio.NewReader(os.Stdin)

	input, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil
}

func readValidString(prompt string) string {
	for {
		input, err := readString(prompt)
		if err == nil {
			return input
		}
		printError("Invalid input please enter a valid input!")
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func toUpperString(s string) string {
	return strings.ToUpper(s)
}

func toLowerString(s string) string {
	return strings.ToLower(s)
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(input string) {
	fmt.Printf("String after Upper: %s\n", toUpperString(input))
	fmt.Printf("String after Lower: %s\n", toLowerString(input))
}

// ======================
//         MAIN
// ======================

func main() {
	printResult(readValidString(""))
}
