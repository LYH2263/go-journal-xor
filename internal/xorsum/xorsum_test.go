package xorsum_test
import ("testing"; "github.com/LYH2263/go-journal-xor/internal/xorsum")
func TestChecksumConsistent(t *testing.T) {
	data := []byte("journal")
	w := xorsum.Write(data)
	if !xorsum.Check(data, w) { t.Fatal("mismatch") }
}
