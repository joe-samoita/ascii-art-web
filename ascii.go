package main

import (
	"bufio"
	"os"
	"strings"
)

// LoadBanner loads a banner file into a map[rune][]string
func LoadBanner(filename string) (map[rune][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	banner := make(map[rune][]string)
	scanner := bufio.NewScanner(file)

	var lines []string
	char := rune(32) // ASCII starts at space

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			if len(lines) == 8 {
				banner[char] = lines
				lines = []string{}
				char++
			}
			continue
		}

		lines = append(lines, line)
	}

	if len(lines) == 8 {
		banner[char] = lines
	}

	return banner, scanner.Err()
}

// RenderLine converts a string into ASCII art lines
func RenderLine(line string, banner map[rune][]string) []string {
	asciiLines := make([]string, 8)

	for _, ch := range line {
		art, ok := banner[ch]
		if !ok {
			art = banner[' '] // fallback to space
		}

		for i := 0; i < 8; i++ {
			if ch != ' ' {
				asciiLines[i] += strings.TrimRight(art[i], " ")
			} else {
				asciiLines[i] += art[i]
			}
		}
	}

	return asciiLines
}
