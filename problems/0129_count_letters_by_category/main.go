// ════════════════════════════════════════════════════════════════════════════
// ## 🔷 Problem 129: count_letters_by_category.go
// ════════════════════════════════════════════════════════════════════════════
// **Category:** Strings & Custom Types | النصوص والأنواع المخصصة
// **Difficulty:** Medium | متوسط
// **Source:** programmingadvices.com
// ════════════════════════════════════════════════════════════════════════════

// ────────────────────────────────────────────────────────────────────────────
// 📝 DESCRIPTION | الوصف
// ────────────────────────────────────────────────────────────────────────────
//
// English:
// Write a program that reads a line of text from the user, then reports
// three counts: total character length, number of capital letters, and
// number of small (lowercase) letters. Implement this two ways for
// comparison: (1) three separate, dedicated counting functions, and (2) one
// general countLetters function that takes a category value (All, Capital,
// or Small) and switches its behavior accordingly.
//
// Since Go has no default parameter values, there's no way to make the
// category argument of the general version optional the way some other
// languages allow — every call site must pass an explicit category value.
// A small custom type built with a typed constant block (using iota) is
// the idiomatic Go stand-in for what would otherwise be an enum, and gives
// the category argument a clear, restricted set of valid values instead of
// an easily-misused bare int or string.
//
// العربية:
// اكتب برنامجًا يقرأ سطرًا من النص من المستخدم، ثم يُبلّغ عن ثلاثة أعداد:
// إجمالي طول النص، عدد الأحرف الكبيرة، وعدد الأحرف الصغيرة. نفّذ هذا
// بطريقتين للمقارنة: (1) ثلاث دوال عد منفصلة مخصصة، و(2) دالة عامة واحدة
// countLetters تأخذ قيمة فئة (الكل، كبيرة، أو صغيرة) وتُبدّل سلوكها وفقًا
// لذلك.
//
// بما أن غو لا تملك قيمًا افتراضية للمعاملات، فلا توجد طريقة لجعل معامل
// الفئة في النسخة العامة اختياريًا كما تسمح بعض اللغات الأخرى — كل موضع
// استدعاء يجب أن يمرر قيمة فئة صريحة. نوع مخصص صغير مبني بكتلة ثوابت
// مُصنَّفة (باستخدام iota) هو البديل الاعتيادي في غو لما سيكون enum في
// لغات أخرى، ويمنح معامل الفئة مجموعة واضحة ومحدودة من القيم الصالحة بدلاً
// من int أو string خام يسهل إساءة استخدامه.
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 💡 EXAMPLES | الأمثلة
// ────────────────────────────────────────────────────────────────────────────
//
// Example 1:
// Input:  "Hello World"
// Output: String Length = 11
//         Capital Letters Count = 2
//         Small Letters Count = 8
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// ⚠️ CONSTRAINTS | القيود
// ────────────────────────────────────────────────────────────────────────────
//
// • The custom category type must restrict values to exactly All, Capital,
//   and Small | يجب أن يُقيّد نوع الفئة المخصص القيم إلى الكل، كبيرة، وصغيرة بالضبط
// • Both implementations (dedicated functions vs. general function) must
//   produce identical results for the same input | يجب أن ينتج كلا
//   التنفيذين (الدوال المخصصة مقابل الدالة العامة) نفس النتائج لنفس المدخل
// • Spaces, digits, and punctuation count toward total length but not
//   toward either letter category | المسافات والأرقام وعلامات الترقيم
//   تُحتسب ضمن الطول الكلي لكن ليس ضمن أي فئة حرفية
//
// ────────────────────────────────────────────────────────────────────────────

// ────────────────────────────────────────────────────────────────────────────
// 🔧 FUNCTION SIGNATURES | توقيعات الدوال
// ────────────────────────────────────────────────────────────────────────────
//
// type LetterCategory int
// const (AllLetters LetterCategory = iota; CapitalLetters; SmallLetters)
// func readString(prompt string) string
// func countCapitalLetters(s string) int
// func countSmallLetters(s string) int
// func countLetters(s string, category LetterCategory) int
//
// ────────────────────────────────────────────────────────────────────────────
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ======================
//   UTILITY
// ======================

func printError(prompt string) {
	fmt.Printf("X Error : %s", prompt)
}

type LetterCategory int

const (
	AllLetters LetterCategory = iota
	CapitalLetters
	SmallLetters
)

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

// ======================
//   PROCESSING FUNCTIONS
// ======================

func countCapitalLetters(s string) int {
	count := 0

	runes := []rune(s)
	for _, value := range runes {
		if unicode.IsUpper(value) {
			count++
		}
	}
	return count
}

func countSmallLetters(s string) int {
	count := 0
	for _, value := range s {
		if unicode.IsLower(value) {
			count++
		}
	}
	return count
}

func countLetters(s string, category LetterCategory) int {
	switch category {
	case AllLetters:
		return utf8.RuneCountInString(s)
	case CapitalLetters:
		return countCapitalLetters(s)
	case SmallLetters:
		return countSmallLetters(s)
	default:
		panic(fmt.Sprintf("invalid LetterCategory: %d", category))
	}
}

// ======================
//     OUTPUT FUNCTIONS
// ======================

func printResult(input string) {
	fmt.Printf("String Length = %d\n", countLetters(input, AllLetters))
	fmt.Printf("Capital Letters Count = %d\n", countLetters(input, CapitalLetters))
	fmt.Printf("Small Letters Count = %d\n", countLetters(input, SmallLetters))
}

// ======================
//         MAIN
// ======================

func main() {
	printResult(readString(""))
}
