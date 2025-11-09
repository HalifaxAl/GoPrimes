package primes

import (
    "math/big"
    "testing"
)

func TestFindFirst25Primes(t *testing.T) {
    want := []string{"2","3","5","7","11","13","17","19","23","29","31","37","41","43","47","53","59","61","67","71","73","79","83","89","97"}

    primesList, err := FindPrimes(25)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(primesList) != 25 {
        t.Fatalf("expected 25 primes, got %d", len(primesList))
    }

    for i, p := range primesList {
        if p.String() != want[i] {
            t.Fatalf("prime[%d] = %s, want %s", i, p.String(), want[i])
        }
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
