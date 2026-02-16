package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	input := strings.Join(os.Args[1:], " ")
	input = strings.ReplaceAll(input,"\\n","\n")
	lines := strings.Split(input, "\n")

	banner, err := LoadBanner("banners/standard.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, line := range lines {
		if line == "" {
			fmt.Println()
			continue
		}

		asciiLines := RenderLine(line, banner)
		for _, l := range asciiLines {
			fmt.Println(l)
		}
	}
}

func LoadBanner(filename string) (map[rune][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	banner := make(map[rune][]string)
	scanner := bufio.NewScanner(file)

	var lines []string
	char := rune(32)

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

func RenderLine(line string, banner map[rune][]string) []string {
	asciiLines := make([]string, 8)

	for _, ch := range line {
		art, ok := banner[ch]
		if !ok {
			art = banner[' ']
		}

		for i := 0; i < 8; i++ {
			// Trim only the right side of non-space characters to avoid extra padding
			if ch != ' ' {
				asciiLines[i] += strings.TrimRight(art[i], " ")
			} else {
				// Keep spaces as-is for space character
				asciiLines[i] += art[i]
			}
		}
	}

	return asciiLines
}
