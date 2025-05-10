package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"strconv"
	"time"
)

// func Generate6DigitOtp() string {
// 	source := rand.NewSource(time.Now().UnixNano())
// 	r := rand.New(source)

// 	randInt := r.Intn(900000) + 100000
// 	return strconv.Itoa(randInt)
// }

func Generate6DigitOtp() string {
	randomBytes := make([]byte, 8)
	_, err := rand.Read(randomBytes) // ✅ crypto/rand.Read is secure and not deprecated
	if err != nil {
		// Fallback to time-based entropy
		now := time.Now().UnixNano()
		binary.LittleEndian.PutUint64(randomBytes, uint64(now))
	}

	timestamp := time.Now().UnixNano()
	hashInput := append(randomBytes,
		byte(timestamp),
		byte(timestamp>>8),
		byte(timestamp>>16),
		byte(timestamp>>24),
	)

	hash := sha256.Sum256(hashInput)
	number := binary.BigEndian.Uint32(hash[:4])
	otp := int(number%900000) + 100000

	return strconv.Itoa(otp)
}
