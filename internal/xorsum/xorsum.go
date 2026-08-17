package xorsum
const seed = byte(0xFF)
func Write(data []byte) byte {
	var x byte = seed
	for _, b := range data { x ^= b }
	return x
}
func Check(data []byte, want byte) bool { return Write(data) == want }
