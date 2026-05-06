package internal

import (
	"fmt"
	"os"
	"strings"
)

func ReadInput(filePath string) []string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Input file is 404!" + "\033[31m" + " YOU **** 🤬" + "\033[0m")
		os.Exit(0)
	}

	readableData := string(data)

	//Removing Line Break Characters==============================================================
	readableData = strings.ReplaceAll(readableData, "\v", "\n")
	readableData = strings.ReplaceAll(readableData, "\r", "\n")
	readableData = strings.ReplaceAll(readableData, "\f", "\n")

	lines := strings.Split(readableData, "\n")
	emptyLineCount := 0
	linesData := []string{}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if emptyLineCount == 0 {
				emptyLineCount++
				linesData = append(linesData, line)
			}
		} else {
			emptyLineCount = 0
			linesData = append(linesData, line)
		}
	}
	return linesData
}
