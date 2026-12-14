// Offline recovery. Never overwrite an existing database or open an unverified archive.
package main

import (
	"fmt"
	"github.com/Sownix21/xS-UI/internal/sealed"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "open-backup input.enc new.db")
		os.Exit(2)
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	data, err := sealed.Open(b, os.Getenv("XS_BACKUP_KEY"))
	if err != nil {
		panic(err)
	}
	f, err := os.OpenFile(os.Args[2], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		panic(err)
	}
	if _, err = f.Write(data); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}
