package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "register a generated Ent adapter before running migrations")
	os.Exit(2)
}
