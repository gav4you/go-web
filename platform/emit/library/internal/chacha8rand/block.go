//go:build goweb

package chacha8rand

// block does what Go's assembly code does. Go's version in Go looks at the same memory as
// numbers of 32 and of 64 bits.
func block(seed *[4]uint64, blocks *[32]uint64, counter uint32) {
	for i := range uint32(4) {
		start := [16]uint32{0x61707865, 0x3320646e, 0x79622d32, 0x6b206574}
		for j, s := range seed {
			start[4+2*j], start[5+2*j] = uint32(s), uint32(s>>32)
		}
		start[12] = counter + i
		b := start
		for range 4 {
			for j := range 4 {
				quarter(&b, j, 4+j, 8+j, 12+j)
			}
			for j := range 4 {
				quarter(&b, j, 4+(j+1)%4, 8+(j+2)%4, 12+(j+3)%4)
			}
		}
		for j := range b {
			if j >= 4 && j < 12 {
				b[j] += start[j]
			}
			// The four blocks take turns, two of them in each number.
			at := &blocks[2*j+int(i/2)]
			if i%2 == 0 {
				*at = uint64(b[j])
			} else {
				*at |= uint64(b[j]) << 32
			}
		}
	}
}

func quarter(x *[16]uint32, a, b, c, d int) {
	x[a] += x[b]
	x[d] ^= x[a]
	x[d] = x[d]<<16 | x[d]>>16
	x[c] += x[d]
	x[b] ^= x[c]
	x[b] = x[b]<<12 | x[b]>>20
	x[a] += x[b]
	x[d] ^= x[a]
	x[d] = x[d]<<8 | x[d]>>24
	x[c] += x[d]
	x[b] ^= x[c]
	x[b] = x[b]<<7 | x[b]>>25
}
