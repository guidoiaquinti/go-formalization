package gcmref

// ghashBlock uses the reflected representation of the GCM field.
func ghashBlock(x, key [16]byte) [16]byte {
	var result [16]byte
	for _, octet := range x {
		for bit := 7; bit >= 0; bit-- {
			if octet&(1<<bit) != 0 {
				for i := range result {
					result[i] ^= key[i]
				}
			}
			reduce := key[15]&1 != 0
			for i := 15; i > 0; i-- {
				key[i] = key[i]>>1 | key[i-1]<<7
			}
			key[0] >>= 1
			if reduce {
				key[0] ^= 0xe1
			}
		}
	}
	return result
}

// Hash computes GHASH with a bit-serial field multiplier.
func Hash(key [16]byte, inputs [][]byte) [16]byte {
	var output [16]byte
	for _, input := range inputs {
		for i := 0; i < len(input); i += 16 {
			for j, b := range input[i:min(i+16, len(input))] {
				output[j] ^= b
			}
			output = ghashBlock(output, key)
		}
	}
	return output
}
