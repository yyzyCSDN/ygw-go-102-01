package record

import (
	"fmt"

	"github.com/cespare/xxhash/v2"
)

func Fingerprint(data []byte) string {
	h := xxhash.New()
	_, _ = h.Write(data)
	return fmt.Sprintf("%016x", h.Sum64())
}
