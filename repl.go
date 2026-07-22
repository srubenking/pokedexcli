package main

import "strings"

func cleanInput(text string) []string {
	strings := strings.Fields(strings.ToLower(text))
	return strings
}
