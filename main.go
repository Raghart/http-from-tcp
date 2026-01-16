package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("there was a problem while trying to open the msg file: %v", err)
	}
	defer file.Close()

	strChannel := getLinesChannel(file)
	for line := range strChannel {
		fmt.Printf("read: %s\n", line)
	}
}
