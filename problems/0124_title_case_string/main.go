// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 124: title_case_string.go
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
// first letter of every word to uppercase (leaving the rest of each word
// unchanged), and prints the resulting string.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يحوّل الحرف الأول من كل
// كلمة إلى حرف كبير (تاركًا باقي كل كلمة دون تغيير)، ويطبع النص الناتج.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "welcome to the go language"
// Output: "Welcome To The Go Language"
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Only the first letter of each word changes; the rest of the word is
//   untouched | فقط الحرف الأول من كل كلمة يتغير؛ باقي الكلمة لا يُمس
// • Word separators (spaces) must be preserved exactly as in the original
//   spacing pattern (or normalized via strings.Fields — either is
//   acceptable) | فواصل الكلمات (المسافات) يجب الحفاظ عليها كما في نمط
//   المسافات الأصلي (أو تطبيعها عبر strings.Fields — كلاهما مقبول)
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func titleCase(s string) string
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
	fmt.Printf("X Error: %s!\n", prompt)
}

// ======================
//     INPUT FUNCTIONS
// ======================

func readString(prompt string) (string, error) {
	fmt.Printf("%s: ", prompt)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	return input, nil
}

func readValidString(prompt string) string {
	for {
		input, err := readString(prompt)
		if err == nil {
			return input
		}

		printError("invalid input please enter a valid input!")
	}
}

// ======================
//   PROCESSING FUNCTIONS
// ======================

func titleCase(s string) string {
	words := strings.Fields(s)

	var output strings.Builder

	for _, value := range words {
		firstLetter := unicode.ToUpper(rune(value[0]))
		lastLetters := value[1:]

		output.WriteString(string(firstLetter))
		output.WriteString(lastLetters)
		output.WriteString(" ")
	}

	return output.String()
}

// ======================
//         MAIN
// ======================

func main() {
	fmt.Println(titleCase(readValidString("please enter")))
}
