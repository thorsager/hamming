package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/thorsager/distance/hamming"
)

var a, b string

func main() {
	flag.StringVar(&a, "a", "", "first file")
	flag.StringVar(&b, "b", "", "second file")
	flag.Parse()
	if a == "" || b == "" {
		fmt.Fprintf(os.Stderr, "both a and b files are required\n")
		return
	}

	fha, err := os.Open(a)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to open file: %s\n", err)
		return
	}
	defer fha.Close()

	fhb, err := os.Open(b)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to open file: %s\n", err)
		return
	}
	defer fhb.Close()

	hashA, err := hamming.Simhash(fha)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to calculate SimHash: %s\n", err)
		return
	}

	hashB, err := hamming.Simhash(fhb)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to calculate SimHash: %s\n", err)
		return
	}

	distance := hamming.Distance(hashA, hashB)

	fmt.Printf("Hamming distance between %s and %s is: %d\n", a, b, distance)
}
