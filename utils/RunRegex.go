package utils

import (
	"fmt"
	"regexp"
)

func RunRegex(input string, pattern string) (string, error) {
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return "", fmt.Errorf("no matches found")
	}
	return matches[1], nil
}
