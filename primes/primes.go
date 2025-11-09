package primes

import (
    "math/big"
    "strings"
)

// FindPrimes finds the first `count` prime numbers using big integers.
// It applies simple digit heuristics (even trailing digit, divisible-by-3 digit sum, trailing 5)
// and then trial divides by previously found primes.
func FindPrimes(count int) ([]*big.Int, error) {
    if count <= 0 {
        return nil, nil
    }

    var primes []*big.Int
    one := big.NewInt(1)

    test := big.NewInt(2)

    for len(primes) < count {
        if isPrime(test, primes) {
            // store a copy
            n := new(big.Int).Set(test)
            primes = append(primes, n)
        }
        test.Add(test, one)
    }

    return primes, nil
}

func isPrime(n *big.Int, primes []*big.Int) bool {
    // handle small primes explicitly
    if n.Cmp(big.NewInt(2)) == 0 || n.Cmp(big.NewInt(3)) == 0 || n.Cmp(big.NewInt(5)) == 0 {
        return true
    }

    s := n.String()
    last := s[len(s)-1]

    // 1. rightmost digit even or 0 -> composite
    if strings.ContainsAny(string(last), "02468") {
        return false
    }

    // 2. sum digits recursively until single digit; if in 3,6,9 -> divisible by 3
    if sumDigitsMultipleOf3(s) {
        return false
    }

    // 3. rightmost digit 5 -> composite (except 5 handled above)
    if last == '5' {
        return false
    }

    // 6. trial divide by known primes
    zero := big.NewInt(0)
    for _, p := range primes {
        // if p*p > n we can stop
        pp := new(big.Int).Mul(p, p)
        if pp.Cmp(n) == 1 {
            break
        }
        if new(big.Int).Mod(n, p).Cmp(zero) == 0 {
            return false
        }
    }

    // if none divided it, it's prime
    return true
}

// sumDigitsMultipleOf3 returns true if the recursive sum of digits ends up as 3,6, or 9
func sumDigitsMultipleOf3(s string) bool {
    for {
        sum := 0
        for _, r := range s {
            if r >= '0' && r <= '9' {
                sum += int(r - '0')
            }
        }
        if sum < 10 {
            return sum == 3 || sum == 6 || sum == 9
        }
        s = intToString(sum)
    }
}

func intToString(v int) string {
    // simple conversion; avoids importing strconv for a tiny helper
    if v == 0 {
        return "0"
    }
    neg := v < 0
    if neg {
        v = -v
    }
    var b []byte
    for v > 0 {
        d := byte('0' + (v % 10))
        b = append([]byte{d}, b...)
        v /= 10
    }
    if neg {
        b = append([]byte{'-'}, b...)
    }
    return string(b)
}
