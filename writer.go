package main

import (
	"fmt"
	"io"
	"os"
)

func store() {
	f, err := os.Create("Writing.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	n, err := writeString("Hello World!!!!", f)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Written bytes: %d\n", n)
}

func writeString(s string, w io.Writer) (int, error) {
	n, err := w.Write([]byte(s))
	if err != nil {
		return 0, fmt.Errorf("error ccured while writing: %d", err)  
	}
	return n, nil
}
