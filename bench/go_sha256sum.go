package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func hashReader(r io.Reader, name string) error {
	h := sha256.New()
	buf := make([]byte, 65536)
	if _, err := io.CopyBuffer(h, r, buf); err != nil {
		return err
	}
	fmt.Printf("%s  %s\n", hex.EncodeToString(h.Sum(nil)), name)
	return nil
}

func main() {
	if len(os.Args) <= 1 {
		if err := hashReader(os.Stdin, "-"); err != nil {
			os.Exit(1)
		}
		return
	}
	for _, p := range os.Args[1:] {
		if p == "-" {
			if err := hashReader(os.Stdin, "-"); err != nil {
				os.Exit(1)
			}
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			os.Exit(1)
		}
		err = hashReader(f, p)
		f.Close()
		if err != nil {
			os.Exit(1)
		}
	}
}
