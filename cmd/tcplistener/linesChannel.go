package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	strChan := make(chan string)
	go func() {
		defer f.Close()
		defer close(strChan)
		currentLine := ""
		for {
			buffer := make([]byte, 8)
			n, err := f.Read(buffer)

			if err != nil {
				if currentLine != "" {
					strChan <- fmt.Sprintf("%s", currentLine)
					currentLine = ""
				}

				if errors.Is(err, io.EOF) {
					currentLine = ""
					break
				}
				break
			}

			str := string(buffer[:n])
			strParts := strings.Split(str, "\n")

			for i := 0; i < len(strParts)-1; i++ {
				strChan <- fmt.Sprintf("%s%s", currentLine, strParts[i])
				currentLine = ""
			}
			currentLine += strParts[len(strParts)-1]
		}
	}()
	return strChan
}
