package vrcclient

import (
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

func generateTotp(secretKey string) (string, error) {
	keyBytes, err := decodeKey(secretKey)
	if err != nil {
		return "", err
	}

	return totpString(keyBytes, time.Now(), 6), nil
}

func decodeKey(key string) ([]byte, error) {
	//nolint:wrapcheck
	return base32.StdEncoding.DecodeString(strings.ToUpper(strings.ReplaceAll(key, " ", "")))
}

func hotp(key []byte, counter uint64, digits int) int {
	h := hmac.New(sha1.New, key)
	_ = binary.Write(h, binary.BigEndian, counter)
	sum := h.Sum(nil)
	v := binary.BigEndian.Uint32(sum[sum[len(sum)-1]&0x0F:]) & 0x7FFFFFFF
	d := uint32(1)
	for i := 0; i < digits && i < 8; i++ {
		d *= 10
	}
	return int(v % d)
}

func totp(key []byte, t time.Time, digits int) int {
	return hotp(key, uint64(t.UnixNano())/30e9, digits) //nolint:gosec
}

func totpString(key []byte, t time.Time, digits int) string {
	return fmt.Sprintf("%0*d", digits, totp(key, t, digits))
}
