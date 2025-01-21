package main

import (
	"os"
)

func main() {
	os.Stdout.Write([]byte("0123456789\n"))
}
