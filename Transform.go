package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)
var (
	punctRegex = regexp.MustCompile(`\s+([.,!?:;]+)`)
	quoteRegex = regexp.MustCompile(`'\s+(\S+.*?\S+)\s+'`)
	vowelRegex = regexp.MustCompile(`(?i)^[aeiouh]`)
)
func Transform(input string) string {
	result := applyCommands(input)
	result = fixArticles(result)
	result = fixPunctuation(result)
	result = fixQuotes(result)
	return strings.TrimSpace(result)
}
func applyCommands(text string) string {
	tokens := strings.Fields(text)
	var out []string

	for _, tok := range tokens {
		if strings.HasPrefix(tok, "(") && strings.HasSuffix(tok, ")") {
			inner := strings.SplitN(tok[1:len(tok)-1], ",", 2)
			cmd := strings.TrimSpace(inner[0])
			count := 1
			if len(inner) == 2 {
				if n, err := strconv.Atoi(strings.TrimSpace(inner[1])); err == nil && n > 0 {
					count = n
				}
			}
			start := len(out) - count
			if start < 0 {
				start = 0
			}
			for i := start; i < len(out); i++ {
				out[i] = applyOne(out[i], cmd)
			}
		} else {
			out = append(out, tok)
		}
	}
	return strings.Join(out, " ")
}

func applyOne(word, cmd string) string {
	switch cmd {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		if len(word) == 0 {
			return word
		}
		return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	case "hex":
		if val, err := strconv.ParseInt(word, 16, 64); err == nil {
			return strconv.FormatInt(val, 10)
		}
		fmt.Printf("warning: %q is not valid hex\n", word)
	case "bin":
		if val, err := strconv.ParseInt(word, 2, 64); err == nil {
			return strconv.FormatInt(val, 10)
		}
		fmt.Printf("warning: %q is not valid binary\n", word)
	}
	return word
}

func fixArticles(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			if vowelRegex.MatchString(words[i+1]) {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return strings.Join(words, " ")
}

func fixPunctuation(text string) string {
	return punctRegex.ReplaceAllString(text, "$1")
}

func fixQuotes(text string) string {
	return quoteRegex.ReplaceAllString(text, "'$1'")
}