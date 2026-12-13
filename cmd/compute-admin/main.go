package main

import (
	"fmt"
	"graphicsmanager.local/community/internal/adapters/outbound/compute"
	"os"
)

func main() {
	if e := compute.Admin(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
