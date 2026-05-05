package internal

import (
	"fmt"
	"os"
	"strings"
)

func Output(outputContent []string, filePath string) {
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Output file is 404!" + "\033[31m" + " YOU **** 🤬" + "\033[0m")
	}

	Header()

	for _, line := range outputContent {
		fmt.Println(line)
		line = strings.Replace(line, "\033[0m", "", -1)
		line = strings.Replace(line, "\033[34m", "", -1)
		line = strings.Replace(line, "\033[92m", "", -1)
		file.WriteString(line)
		file.WriteString(string('\n'))
	}
}
