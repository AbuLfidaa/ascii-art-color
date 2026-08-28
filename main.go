package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// ANSI color codes
const (
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorWhite   = "\033[37m"
	ColorReset   = "\033[0m"
)

func formular(b byte) int {
	return (int(b)-32)*9 + 1
}

func getColor(name string) (string, bool) {
	colorMap := map[string]string{
		"red":     ColorRed,
		"green":   ColorGreen,
		"yellow":  ColorYellow,
		"blue":    ColorBlue,
		"magenta": ColorMagenta,
		"cyan":    ColorCyan,
		"white":   ColorWhite,
	}
	c, ok := colorMap[strings.ToLower(name)]
	return c, ok
}

func Starter(str, colorTarget, color string) string {
	strSplit := strings.Split(str, "\\n")

	fileName := "standard.txt"

	var builder strings.Builder

	file, err := os.ReadFile(fileName)

	if err != nil {
		log.Fatal(err)
	}

	data := strings.Split(string(file), "\n")

	for _, s := range strSplit {
		if s == "" {
			builder.WriteByte('\n')
			continue
		}

		// Build a per-character color map for this line
		colored := make([]bool, len(s))
		if color != "" {
			if colorTarget == "" {
				// No substring specified — color everything
				for k := range colored {
					colored[k] = true
				}
			} else {
				// Mark every occurrence of colorTarget in s
				searchFrom := 0
				for {
					idx := strings.Index(s[searchFrom:], colorTarget)
					if idx == -1 {
						break
					}
					abs := searchFrom + idx
					for k := abs; k < abs+len(colorTarget); k++ {
						colored[k] = true

					}
					searchFrom = abs + len(colorTarget)

				}
			}
		}

		for i := 0; i < 8; i++ {
			for j := 0; j < len(s); j++ {
				lineNo := formular(s[j])
				line := data[lineNo+i]
				if colored[j] {
					builder.WriteString(color + line + ColorReset)
				} else {
					builder.WriteString(line)
				}
			}
			builder.WriteByte('\n')
		}
	}
	return builder.String()
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("Usage: go run . [--color=<color> [substring]] <text>")
		fmt.Println("Available colors: red, green, yellow, blue, magenta, cyan, white")
		os.Exit(1)
	}

	var colorCode, colorTarget, text string

	i := 0
	for i < len(args) {
		arg := args[i]
		if strings.HasPrefix(arg, "--color=") {
			colorName := strings.TrimPrefix(arg, "--color=")
			var ok bool
			colorCode, ok = getColor(colorName)
			if !ok {
				fmt.Printf("Unknown color '%s'. Available: red, green, yellow, blue, magenta, cyan, white\n", colorName)
				os.Exit(1)
			}
			// Peek ahead: if the next arg is not the last arg, treat it as the substring
			if i+1 < len(args)-1 {
				i++
				colorTarget = args[i]
			}
			// If next arg is the last arg, no substring was given — color whole string
		} else {
			text = arg
		}
		i++
	}

	if text == "" {
		fmt.Println("Error: no text provided")
		fmt.Println("Usage: go run . [--color=<color> [substring]] <text>")
		os.Exit(1)
	}

	fmt.Print(Starter(text, colorTarget, colorCode))
}
