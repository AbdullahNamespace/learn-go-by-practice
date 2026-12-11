// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 135: words_in_string.go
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
// Write a program that reads a line of text from the user, extracts every
// individual word from it, and prints each word on its own line.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يستخرج كل كلمة فردية منه،
// ويطبع كل كلمة في سطر منفصل.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Your string words are here"
// Output: Your
//         string
//         words
//         are
//         here
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Multiple consecutive spaces must not produce empty words | المسافات
//   المتعددة المتتالية يجب ألا تُنتج كلمات فارغة
// • Leading and trailing whitespace must be ignored | المسافات في البداية
//   والنهاية يجب تجاهلها
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func wordsInString(s string) []string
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

var reader = bufio.NewReader(os.Stdin)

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
			printError("Cannot read line try again!")
			continue
		}

		return line
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func wordsInString(s string) []string {
	return strings.Fields(s)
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
	printStringArray(wordsInString(readString("Please enter txt")))
}
