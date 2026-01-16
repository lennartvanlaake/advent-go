package generic

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func Hello() {
	fmt.Println("HelloWorld")
}

func ReadFile(path string) ([]string, error) {
	fileHandle, err := os.Open(path)
	text := []string{}
	if err != nil {
		return text, err
	}
	defer fileHandle.Close()

	scanner := bufio.NewReader(fileHandle)
	for {
		textLine, err := scanner.ReadString('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			return text, err
		}
		text = append(text, strings.TrimSuffix(textLine, "\n"))
	}
	return text, nil
}
