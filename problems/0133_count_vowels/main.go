// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 133: count_vowels.go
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
// vowels it contains, and prints that count.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يحسب عدد حروف العلة التي
// يحتويها، ويطبع ذلك العدد.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Hello World"
// Output: Number of vowels is: 3
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Must reuse isVowel internally | يجب إعادة استخدام isVowel داخليًا
// • The count is case-insensitive, matching isVowel's behavior | العد غير
//   حساس لحالة الحرف، بما يتوافق مع سلوك isVowel
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func isVowel(ch rune) bool
// func countVowels(s string) int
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

const vowels = "aeiou"

var reader = bufio.NewReader(os.Stdin)

func printError(prompt string) {
	fmt.Printf("X Error: %s\n", prompt)
}

// ======================
//     INPUT FUNCTIONS
// ======================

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
			printError("Cannot read try again!")
			continue
		}

		return line
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func isVowel(ch rune) bool {
	return strings.ContainsRune(vowels, unicode.ToLower(ch))
}

func countVowels(s string) int {
	count := 0

	for _, value := range s {
		if isVowel(value) {
			count++
		}
	}

	return count
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(input string) {
	fmt.Printf("Number of vowels is: %d\n", countVowels(input))
}

// ======================
//         MAIN
// ======================

func main() {
	printResult(readString("Please enter a txt"))
}
