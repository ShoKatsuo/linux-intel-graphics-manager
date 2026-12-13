package main

import (
	"fmt"
	"graphicsmanager.local/community/internal/adapters/outbound/compute"
	"os"
)

func main() {
	var e error
	if len(os.Args) == 2 && os.Args[1] == "session" {
		e = compute.ServeSession()
	} else {
		e = compute.Admin(os.Args[1:])
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
