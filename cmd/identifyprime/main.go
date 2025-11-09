package main

import (
    "fmt"
    "math/big"
    "os"
    "path/filepath"

    "PrimeNumbers/primes"
)

func main() {
    primesList, err := primes.FindPrimes(25)
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }

    // print pretty in 10 columns
    cols := 10
    // determine width
    maxw := 0
    for _, p := range primesList {
        if l := len(p.String()); l > maxw {
            maxw = l
        }
    }

    for i, p := range primesList {
        fmt.Printf("%*s", maxw+2, p.String())
        if (i+1)%cols == 0 {
            fmt.Println()
        }
    }
    // newline at end
    if len(primesList)%cols != 0 {
        fmt.Println()
    }

    // also write a small output file to the project dir as a convenience
    _ = os.WriteFile(filepath.Join(".", "primes_output.txt"), []byte(primesToString(primesList)), 0644)
}

func primesToString(list []*big.Int) string {
    var s string
    for i, p := range list {
        s += p.String()
        if i != len(list)-1 {
            s += "\n"
        }
    }
    return s
}
