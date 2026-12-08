// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 127: invert_letter_case.go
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
// Write a program that reads a single character from the user, inverts its
// letter case (uppercase becomes lowercase and vice versa), and prints the
// result.
//
// العربية:
// اكتب برنامجًا يقرأ حرفًا واحدًا من المستخدم، يعكس حالته (كبير يصبح صغير
// والعكس)، ويطبع النتيجة.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  'A'
// Output: 'a'
//
// Example 2:
// Input:  'g'
// Output: 'G'
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • Non-letter characters (digits, symbols) are returned unchanged | الأحرف
//   غير الأبجدية (أرقام، رموز) تُعاد دون تغيير
// • Must use rune, not byte, as the character type | يجب استخدام rune،
//   وليس byte، كنوع للحرف
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readRune(prompt string) rune
// func invertCase(ch rune) rune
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

func printError(msg string) {
	fmt.Printf("X Error: %s\n", msg)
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

func invertCase(ch rune) rune {
	if unicode.IsLower(ch) {
		return unicode.ToUpper(ch)
	}

	return unicode.ToLower(ch)
}

// ======================
//         MAIN
// ======================

func main() {
	ch := readRune("")
	fmt.Printf("%s\n", string(invertCase(ch)))
}
