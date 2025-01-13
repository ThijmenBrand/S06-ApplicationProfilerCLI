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

func CheckRegexMatch(input string, pattern string) (bool, error) {
	match, err := regexp.MatchString(pattern, input)
	if err != nil {
		return false, fmt.Errorf("faulty Regex: %s", err.Error())
	}
	if match {
		return true, nil
	} else {
		return false, nil
	}
}
