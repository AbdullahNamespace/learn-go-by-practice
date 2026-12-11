// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 134: collect_vowels.go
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
// Write a program that reads a line of text from the user, collects every
// vowel character found in it (in the order they appear, including
// repeats) into a slice, and prints that slice.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، يجمع كل حرف علة موجود فيه
// (بترتيب ظهورها، بما في ذلك التكرارات) في شريحة، ويطبع تلك الشريحة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Hello World"
// Output: Vowels in string are: e o o
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Must reuse isVowel internally | يجب إعادة استخدام isVowel داخليًا
// • Order of appearance must be preserved, including repeated vowels |
//   يجب الحفاظ على ترتيب الظهور، بما في ذلك حروف العلة المكررة
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func isVowel(ch rune) bool
// func collectVowels(s string) []rune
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

func collectVowels(s string) []rune {
	collected := []rune{}

	for _, value := range s {
		if isVowel(value) {
			collected = append(collected, value)
		}
	}

	return collected
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(input string) {
	fmt.Printf("Vowels in string are:")
	for _, ch := range collectVowels(input) {
		fmt.Printf(" %c", ch)
	}
	fmt.Println()
}

// ======================
//         MAIN
// ======================

func main() {
	printResult(readString("Please enter a txt"))
}
