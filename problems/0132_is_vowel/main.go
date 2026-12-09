// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 132: is_vowel.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Strings & Characters | النصوص والأحرف
// **Difficulty:** Easy | سهل
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that reads a single character from the user and
// determines whether it is a vowel (a, e, i, o, or u — case-insensitive),
// printing the result.
//
// العربية:
// اكتب برنامجًا يقرأ حرفًا واحدًا من المستخدم ويحدد ما إذا كان حرف علة
// (a، e، i، o، أو u — بغض النظر عن حالة الحرف)، ويطبع النتيجة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  'E'
// Output: YES Letter 'E' is vowel
//
// Example 2:
// Input:  'z'
// Output: NO Letter 'z' is NOT vowel
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • The check is case-insensitive | الفحص غير حساس لحالة الحرف
// • Only a, e, i, o, u count as vowels | فقط a، e، i، o، u تُحتسب حروف علة
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readRune(prompt string) rune
// func isVowel(ch rune) bool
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

func readRune(prompt string) rune {
	for {
		line, err := readLine(prompt)

		if err != nil {
			printError("Cannot read input!")
			continue
		}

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

func isVowel(ch rune) bool {
	vowels := []rune{'a', 'e', 'o', 'u', 'i'}
	ch = unicode.ToLower(ch)

	for _, value := range vowels {
		if ch == value {
			return true
		}
	}

	return false
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(ch rune) {
	if isVowel(ch) {
		fmt.Printf("YES Letter '%s' is vowel\n", string(ch))
	} else {
		fmt.Printf("NO Letter '%s' is NOT vowel\n", string(ch))
	}
}

// ======================
//         MAIN
// ======================

func main() {
	printResult(readRune(""))
}
