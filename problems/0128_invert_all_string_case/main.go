// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 128: invert_all_string_case.go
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
// Write a program that reads a line of text from the user, inverts the
// letter case of every character in the string (uppercase becomes
// lowercase and vice versa), and prints the resulting string.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يعكس حالة كل حرف في النص
// (كبير يصبح صغير والعكس)، ويطبع النص الناتج.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Welcome To Go"
// Output: "wELCOME tO gO"
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Must reuse invertCase internally, not reimplement the per-character
//   logic | يجب إعادة استخدام invertCase داخليًا وعدم إعادة كتابة منطق
//   الحرف الواحد
// • Non-letter characters remain unchanged | الأحرف غير الأبجدية تبقى دون
//   تغيير
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func invertCase(ch rune) rune
// func invertAllStringCase(s string) string
//
// ────────────────────────────────────────────────────────────────────────────
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

// ======================
//   UTILITY
// ======================

func printError(prompt string) {
	fmt.Printf("X Error: %s", prompt)
}

// ======================
//     INPUT FUNCTIONS
// ======================

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) (string, error) {
	fmt.Printf("%s :", prompt)

	line, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

func readString(prompt string) string {
	for {
		line, err := readLine(prompt)

		if err != nil {
			printError("Cannot read input!")
			continue
		}

		return line
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func invertCase(ch rune) rune {
	if unicode.IsLower(ch) {
		return unicode.ToUpper(ch)
	}

	return unicode.ToLower(ch)
}

func invertAllStringCase(s string) string {
	runes := []rune(s)

	for index, value := range runes {
		runes[index] = invertCase(value)
	}
	return string(runes)
}

// ======================
//         MAIN
// ======================

func main() {
	fmt.Println(invertAllStringCase(readString("")))
}
