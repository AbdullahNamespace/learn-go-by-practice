// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 136: count_words.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Strings & Math | النصوص والرياضيات
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that reads a line of text from the user, counts how many
// words it contains, and prints that count.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يحسب عدد الكلمات التي
// يحتويها، ويطبع ذلك العدد.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "The number of words in your string is counted"
// Output: The number of words in your string is: 9
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Must reuse wordsInString internally rather than re-splitting manually |
//   يجب إعادة استخدام wordsInString داخليًا بدلاً من إعادة التقسيم يدويًا
// • An empty or whitespace-only input must count as 0 words | الإدخال
//   الفارغ أو المكوَّن من مسافات فقط يجب أن يُحتسب 0 كلمة
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func wordsInString(s string) []string
// func countWords(s string) int
//
// ────────────────────────────────────────────────────────────────────────────

package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

// ======================
//   UTILITY
// ======================

func printError(prompt string) {
	fmt.Printf("X Error : %s\n", prompt)
}

var reader = bufio.NewReader(os.Stdin)

// ======================
//     INPUT FUNCTIONS
// ======================

func readLine(prompt string) (string, error) {
	fmt.Printf("%s : ", prompt)

	line, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	return line, nil
}

func readString(prompt string) string {
	for {
		line, err := readLine(prompt)

		if err != nil {
			printError("Cannot read try again!")
			continue
		}

		return line
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func wordsInString(s string) []string {
	words := []string{}
	start := -1

	for i, ch := range s {
		if unicode.IsSpace(ch) {
			if start != -1 {
				words = append(words, s[start:i])
				start = -1
			}
		} else if start == -1 {
			start = i
		}
	}

	if start != -1 {
		words = append(words, s[start:])
	}

	return words
}

func countWords(s string) int {
	return len(wordsInString(s))
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(s string) {
	fmt.Printf("The number of words in your string is: %d\n", countWords(s))
}

// ======================
//         MAIN
// ======================

func main() {
	printResult(readString("Please enter txt"))
}
