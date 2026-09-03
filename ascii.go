package main

import (
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile("banners/" + filename)
	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(content, "\n")
	charMap := make(map[rune][]string)
	charCode := 32

	for i := 1; i < len(lines); i += 9 {
		if i+8 > len(lines) {
			break
		}
		charMap[rune(charCode)] = lines[i : i+8]
		charCode++
	}

	return charMap, nil
}

func Render(input string, charMap map[rune][]string) string {
	var result strings.Builder

	segments := strings.Split(input, "\n")

	for i, segment := range segments {
		if segment == "" {
			if i < len(segments)-1 {
				result.WriteString("\n")
			}
			continue
		}

		for row := 0; row < 8; row++ {
			for _, ch := range segment {
				if art, exists := charMap[ch]; exists {
					result.WriteString(art[row])
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}
