package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
)

// Never reissue a code during this process, even across users and actions. This
// keeps an old code from accidentally identifying a later approval record.
var confirmationCodePool = struct {
	sync.Mutex
	issued map[string]bool
}{issued: make(map[string]bool)}

func newConfirmationCode() (string, error) {
	confirmationCodePool.Lock()
	defer confirmationCodePool.Unlock()
	// Bound collision retries and fail closed if the finite code space is busy.
	for i := 0; i < 100; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(90000))
		if err != nil {
			return "", fmt.Errorf("generate confirmation code: %w", err)
		}
		code := fmt.Sprintf("%05d", 10000+n.Int64())
		if !confirmationCodePool.issued[code] {
			confirmationCodePool.issued[code] = true
			return code, nil
		}
	}
	return "", fmt.Errorf("confirmation code space unavailable")
}
