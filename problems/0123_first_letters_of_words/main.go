// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 123: first_letters_of_words.go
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
// Write a program that reads a line of text from the user, extracts the
// first letter of every word in that text, and prints each first letter on
// its own line.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يستخرج الحرف الأول من كل
// كلمة في ذلك النص، ويطبع كل حرف أول في سطر منفصل.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Welcome to the Go language"
// Output: W
//         t
//         t
//         G
//         l
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Words are separated by whitespace | الكلمات مفصولة بمسافات
// • Multiple consecutive spaces must not produce empty "words" | المسافات
//   المتعددة المتتالية يجب ألا تُنتج "كلمات" فارغة
// • An empty input line produces an empty result, not an error | سطر إدخال
//   فارغ يُنتج نتيجة فارغة، وليس خطأ
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func firstLettersOfWords(s string) []string
// func printStringArray(arr []string)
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
	fmt.Printf("X Error: %s\n", prompt)
}

// ======================
//     INPUT FUNCTIONS
// ======================

func readString(prompt string) (string, error) {
	fmt.Printf("%s :", prompt)

	var input string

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
		printError("Invalid input please enter a  valid input!")
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func firstLettersOfWords(s string) []string {
	words := strings.Fields(s)

	letters := make([]string, 0, len(words))

	for _, value := range words {
		letters = append(letters, string([]rune(value)[0]))
	}

	return letters
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printStringArray(arr []string) {
	for _, value := range arr {
		fmt.Println(value)
	}
}

// ======================
//         MAIN
// ======================

func main() {
	printStringArray(firstLettersOfWords(readValidString("")))
}
