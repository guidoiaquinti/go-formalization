// Package deflatefixture constructs ordinary RFC 1951 test streams.
package deflatefixture

import "math/bits"

type BitStream struct {
	Data  []byte
	Width int
}

func (p *BitStream) Put(value, width int) {
	for i := range width {
		if p.Width%8 == 0 {
			p.Data = append(p.Data, 0)
		}
		if value>>i&1 != 0 {
			p.Data[p.Width/8] |= 1 << uint(p.Width%8)
		}
		p.Width++
	}
}

func AppendHeader(p *BitStream, used []int, nlit, ndist, mode int) {
	// Each of the 19 length code symbols receives a canonical 4- or
	// 5-bit code. This tree is independently chosen by the Kraft sum.
	width := func(symbol int) int {
		if symbol < 13 {
			return 4
		}
		return 5
	}
	p.Put(nlit-257, 5)
	p.Put(ndist-1, 5)
	p.Put(15, 4)
	order := []int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}
	for _, symbol := range order {
		p.Put(width(symbol), 3)
	}
	add := func(symbol int) {
		length := width(symbol)
		word := symbol
		if length == 5 {
			word += 13
		}
		reversed := int(bits.Reverse16(uint16(word))) >> (16 - length)
		p.Put(reversed, length)
	}
	for i := 0; i < len(used); {
		symbol := used[i]
		run := 1
		for i+run < len(used) && used[i+run] == symbol {
			run++
		}
		switch {
		case symbol == 0 && mode != 0 && run >= 11:
			repeat := min(138, run)
			add(18)
			p.Put(repeat-11, 7)
			i += repeat
		case symbol == 0 && mode != 0 && run >= 3:
			repeat := min(10, run)
			add(17)
			p.Put(repeat-3, 3)
			i += repeat
		case symbol != 0 && mode > 1 && run >= 4:
			add(symbol)
			repeat := min(6, run-1)
			add(16)
			p.Put(repeat-3, 2)
			i += repeat + 1
		default:
			add(symbol)
			i++
		}
	}
}
