package main

import (
	"fmt"
	"os"
)

func output(outputContent []string, filePath string) {
	file, _ := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)

	for _, line := range outputContent {
		file.WriteString(line)
		file.WriteString(string('\n'))
		fmt.Println(line)
	}
}
