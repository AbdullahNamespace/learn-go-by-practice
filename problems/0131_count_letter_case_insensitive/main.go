// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 131: count_letter_case_insensitive.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Strings & Searching | النصوص والبحث
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that reads a line of text and a target character from the
// user, then counts occurrences of that character two ways: once matching
// case exactly (reusing Problem 130's countLetter), and once ignoring case
// (counting both the uppercase and lowercase form together). Both counts
// should be printed.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص وحرفًا مستهدفًا من المستخدم، ثم يحسب
// تكرارات ذلك الحرف بطريقتين: مرة بمطابقة الحالة تمامًا (بإعادة استخدام
// countLetter من المسألة 130)، ومرة بتجاهل الحالة (حساب كل من الصيغة
// الكبيرة والصغيرة معًا). يجب طباعة كلا العددين.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Banana", letter = 'a'
// Output: Letter 'a' Count = 3
//         Letter 'a' Or 'A' Count = 3
//
// Example 2:
// Input:  "Apple", letter = 'a'
// Output: Letter 'a' Count = 0
//         Letter 'a' Or 'A' Count = 1
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func readRune(prompt string) rune
// func countLetter(s string, target rune) int
// func countLetterIgnoreCase(s string, target rune) int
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
	fmt.Printf("X Error: %s\n", prompt)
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

func readRune(prompt string) rune {
	for {
		line := readString(prompt)

		runes := []rune(line)

		if len(runes) != 1 {
			printError("Please enter exactly one character!")
			continue
		}

		return runes[0]
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func countLetter(s string, target rune) int {
	count := 0

	for _, value := range s {
		if value == target {
			count++
		}
	}

	return count
}

func countLetterIgnoreCase(s string, target rune) int {
	count := 0
	target = unicode.ToLower(target)
	s = strings.ToLower(s)

	for _, value := range s {
		if value == target {
			count++
		}
	}

	return count
}

func invertLetter(ch rune) rune {
	other := unicode.ToUpper(ch)
	if unicode.IsUpper(ch) {
		other = unicode.ToLower(ch)
	}
	return other
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(line string, ch rune) {
	fmt.Printf("Letter '%s' Count = %d\n", string(ch), countLetter(line, ch))
	fmt.Printf("Letter '%s' Or '%s' Count = %d\n", string(ch), string(invertLetter(ch)), countLetterIgnoreCase(line, ch))
}

// ======================
//         MAIN
// ======================

func main() {
	line := readString("Please enter txt")
	ch := readRune("Please enter character")
	printResult(line, ch)
}
