package main

import (
    "fmt"
    "math/big"
    "os"
    "path/filepath"
    "strconv"
    "time"
    "PrimeNumbers/primes"
)

func main() {
    count := 25
    outputToFile := false
    for i := 1; i < len(os.Args); i++ {
        if os.Args[i] == "--file" {
            outputToFile = true
        } else {
            n, err := strconv.Atoi(os.Args[i])
            if err == nil && n > 0 {
                count = n
            } else if err == nil && n <= 0 {
                fmt.Fprintf(os.Stderr, "Error: argument must be a positive integer (got '%s')\n", os.Args[i])
                os.Exit(1)
            }
        }
    }

    start := time.Now()
    primesList, err := primes.FindPrimes(count)
    elapsed := time.Since(start)
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }

    if outputToFile {
        timestamp := time.Now().Format("20060102_150405")
        outdir := "/tmp/identifyprime"
        if err := os.MkdirAll(outdir, 0755); err != nil {
            fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
            os.Exit(1)
        }
        filename := fmt.Sprintf("%s/primes_output_%d_%s.txt", outdir, count, timestamp)
        // Prepare pretty output in 10 columns
        cols := 10
        maxw := 0
        for _, p := range primesList {
            if l := len(p.String()); l > maxw {
                maxw = l
            }
        }
        var outText string
        for i, p := range primesList {
            outText += fmt.Sprintf("%*s", maxw+2, p.String())
            if (i+1)%cols == 0 {
                outText += "\n"
            }
        }
        if len(primesList)%cols != 0 {
            outText += "\n"
        }
        outText += fmt.Sprintf("\nElapsed time: %d nanoseconds\n", elapsed.Nanoseconds())

        err := os.WriteFile(filename, []byte(outText), 0644)
        if err != nil {
            fmt.Fprintf(os.Stderr, "Error writing to file: %v\n", err)
            os.Exit(1)
        }
        fmt.Printf("Primes written to %s\n", filename)
        fmt.Printf("Elapsed time: %d nanoseconds\n", elapsed.Nanoseconds())
        return
    }

    // print pretty in 10 columns
    cols := 10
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
    if len(primesList)%cols != 0 {
        fmt.Println()
    }

    // also write a small output file to the project dir as a convenience
    _ = os.WriteFile(filepath.Join(".", "primes_output.txt"), []byte(primesToString(primesList)), 0644)

    fmt.Printf("\nElapsed time: %d nanoseconds\n", elapsed.Nanoseconds())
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
