package benchmarks

import (
	"time"

	oqs "github.com/open-quantum-safe/liboqs-go/oqs"
)

func SingleOpBenchmark(opType, kemName string, iterations int) (avgTimeNs float64) {
	kem := oqs.KeyEncapsulation{}
	if err := kem.Init(kemName, nil); err != nil {
		panic(err)
	}
	defer kem.Clean()

	var sum time.Duration
	var publicKey []byte
	var ciphertext []byte
	var err error

	if opType == "Encap" || opType == "Decap" {
		publicKey, _ = kem.GenerateKeyPair()
	}
	if opType == "Decap" {
		ciphertext, _, err = kem.EncapSecret(publicKey)
		if err != nil {
			panic(err)
		}
	}

	for i := 0; i < iterations; i++ {
		start := time.Now()

		switch opType {
		case "KeyGen":
			_, _ = kem.GenerateKeyPair()
		case "Encap":
			_, _, err = kem.EncapSecret(publicKey)
		case "Decap":
			_, err = kem.DecapSecret(ciphertext)
		default:
			panic("Invalid operation type")
		}

		if err != nil {
			panic(err)
		}
		sum += time.Since(start)
	}

	avgTimeNs = float64(sum.Nanoseconds()) / float64(iterations)
	return
}
