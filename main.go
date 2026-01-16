package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("there was a problem while trying to open the msg file: %v", err)
	}
	defer file.Close()

	for {
		eight_bytes := make([]byte, 8)
		n, err := file.Read(eight_bytes)

		if errors.Is(err, io.EOF) && n == 0 {
			return
		}

		fmt.Printf("read: %s\n", eight_bytes[:n])
	}
}
