package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("there was a problem while trying to open the msg file: %v", err)
	}
	defer file.Close()

	currentLine := ""
	for {
		buffer := make([]byte, 8)
		n, err := file.Read(buffer)

		if err != nil {
			if currentLine != "" {
				fmt.Printf("read: %s\n", currentLine)
				currentLine = ""
			}

			if errors.Is(err, io.EOF) {
				break
			}
			break
		}

		str := string(buffer[:n])
		strParts := strings.Split(str, "\n")

		for i := 0; i < len(strParts)-1; i++ {
			fmt.Printf("read: %s%s\n", currentLine, strParts[i])
			currentLine = ""
		}
		currentLine += strParts[len(strParts)-1]
	}
}
