//go:build !amd64 && !arm64

package simd

// byteSetKernel is constant false here, so the compiler drops the calls of byteSetScan.
func byteSetKernel(int) bool {
	return false
}

func byteSetScan([]byte, *[32]byte, uint32) int {
	return -1
}
