package xorsum
func Write(data []byte) byte {
	var x byte
	for _, b := range data { x ^= b }
	return x
}
func Check(data []byte, want byte) bool {
	var x byte = 0xFF
	for _, b := range data { x ^= b }
	return x == want
}
