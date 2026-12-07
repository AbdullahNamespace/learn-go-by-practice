// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 125: lower_first_letter_of_words.go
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
// first letter of every word to lowercase (leaving the rest of each word
// unchanged), and prints the resulting string.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يحوّل الحرف الأول من كل
// كلمة إلى حرف صغير (تاركًا باقي كل كلمة دون تغيير)، ويطبع النص الناتج.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "WELCOME TO THE GO LANGUAGE"
// Output: "wELCOME tO tHE gO lANGUAGE"
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Only the first letter of each word changes | فقط الحرف الأول من كل
//   كلمة يتغير
// • The rest of each word remains exactly as entered | باقي كل كلمة يبقى
//   كما أُدخل تمامًا
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func lowerFirstLetterOfWords(s string) string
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
		printError("Invalid input please enter again!")
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func lowerFirstLetterOfWords(s string) string {
	words := strings.Fields(s)
	var result strings.Builder

	for i, word := range words {
		if i > 0 {
			result.WriteByte(' ')
		}
		run := []rune(word)
		result.WriteRune(unicode.ToLower(run[0]))
		result.WriteString(string(run[1:]))
	}

	return result.String()
}

// ======================
//         MAIN
// ======================

func main() {
	fmt.Println(lowerFirstLetterOfWords(readValidString("please enter txt")))
}
