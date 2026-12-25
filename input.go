package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type inputHandler interface {
	read(sc *bufio.Scanner, length int) (string, error)
}

type textInput struct{}

func (textInput) read(sc *bufio.Scanner, length int) (string, error) {
	fmt.Printf("Enter key (%d chars): ", length)
	sc.Scan()

	if err := sc.Err(); err != nil {
		return "", err
	}

	text := sc.Text()
	if len(text) != length {
		return "", fmt.Errorf("Invalid length: got %d, want %d", len(text), length)
	}

	return text, nil
}

type fileInput struct{}

func (fileInput) read(sc *bufio.Scanner, length int) (string, error) {
	fmt.Printf("Enter file path (1 line, %d chars): ", length)
	sc.Scan()

	if err := sc.Err(); err != nil {
		return "", err
	}

	data, err := os.ReadFile(strings.TrimSpace(sc.Text()))
	if err != nil {
		return "", err
	}

	stringData := strings.TrimRight(string(data), "\r\n")
	if len(stringData) != length {
		return "", fmt.Errorf("Invalid length: got %d, want %d", len(stringData), length)
	}

	return stringData, nil
}
