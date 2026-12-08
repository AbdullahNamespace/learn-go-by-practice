// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 130: count_specific_letter.go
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
// Write a program that reads a line of text and a single target character
// from the user, then counts and prints how many times that exact character
// appears in the text.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص وحرفًا مستهدفًا واحدًا من المستخدم، ثم
// يحسب ويطبع عدد مرات ظهور ذلك الحرف بالضبط في النص.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "banana", letter = 'a'
// Output: Letter 'a' Count = 3
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • The comparison is case-sensitive ('A' and 'a' are counted separately)
//   | المقارنة حساسة لحالة الأحرف ('A' و'a' تُحسبان منفصلتين)
// • Must scan the entire string (no early exit, since all occurrences are
//   counted) | يجب فحص النص كاملًا (بدون خروج مبكر، لأن كل التكرارات
//   تُحسب)
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// func readString(prompt string) string
// func readRune(prompt string) rune
// func countLetter(s string, target rune) int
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
	fmt.Printf("X Error : %s", prompt)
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

	runes := []rune(s)
	for _, value := range runes {
		if value == target {
			count++
		}
	}

	return count
}

// ======================
//         MAIN
// ======================

func main() {
	line := readString("please enter text")
	runeToSearch := readRune("please enter letter")
	fmt.Printf("Letter '%s' Count = %d\n", string(runeToSearch), countLetter(line, runeToSearch))
}
