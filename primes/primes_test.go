package primes

import (
    "math/big"
    "testing"
)

func TestFindPrimesVariousCounts(t *testing.T) {
    cases := []struct {
        count int
        want []string
    }{
        {1, []string{"2"}},
        {5, []string{"2","3","5","7","11"}},
        {10, []string{"2","3","5","7","11","13","17","19","23","29"}},
        {25, []string{"2","3","5","7","11","13","17","19","23","29","31","37","41","43","47","53","59","61","67","71","73","79","83","89","97"}},
    }
    for _, tc := range cases {
        primesList, err := FindPrimes(tc.count)
        if err != nil {
            t.Fatalf("unexpected error: %v", err)
        }
        if len(primesList) != tc.count {
            t.Fatalf("expected %d primes, got %d", tc.count, len(primesList))
        }
        for i, p := range primesList {
            if p.String() != tc.want[i] {
                t.Fatalf("prime[%d] = %s, want %s", i, p.String(), tc.want[i])
            }
        }
    }
}
func TestFindPrimesZeroOrNegative(t *testing.T) {
    primesList, err := FindPrimes(0)
    if err != nil {
        t.Fatalf("expected nil error for zero, got %v", err)
    }
    if len(primesList) != 0 {
        t.Fatalf("expected 0 primes for count=0, got %d", len(primesList))
    }
    primesList, err = FindPrimes(-5)
    if err != nil {
        t.Fatalf("expected nil error for negative, got %v", err)
    }
    if len(primesList) != 0 {
        t.Fatalf("expected 0 primes for count=-5, got %d", len(primesList))
    }
}

func TestSumDigitsMultipleOf3(t *testing.T) {
    cases := map[string]bool{
        "3": true,
        "6": true,
        "9": true,
        "12": true, // 1+2=3
        "123": true, // 1+2+3=6
        "11": false,
        "14": false,
        "2": false,
    }

    for s, want := range cases {
        got := sumDigitsMultipleOf3(s)
        if got != want {
            t.Fatalf("sumDigitsMultipleOf3(%s) = %v, want %v", s, got, want)
        }
    }
}

func TestIsPrimeSmallEdgeCases(t *testing.T) {
    primesList := []*big.Int{big.NewInt(2)}
    if !isPrime(big.NewInt(3), primesList) {
        t.Fatalf("3 should be prime")
    }
    if !isPrime(big.NewInt(5), primesList) {
        t.Fatalf("5 should be prime")
    }
}
