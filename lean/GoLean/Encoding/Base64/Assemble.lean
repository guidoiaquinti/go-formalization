namespace GoLean.Encoding.Base64

abbrev Byte := BitVec 8

/-- Go 1.27.0 encoding/base64/base64.go:584–594. -/
def assemble32 (a b c d : Byte) : BitVec 32 × Bool :=
  if a ||| b ||| c ||| d == 255 then (0, false)
  else ((a.zeroExtend 32 <<< 26) ||| (b.zeroExtend 32 <<< 20) |||
    (c.zeroExtend 32 <<< 14) ||| (d.zeroExtend 32 <<< 8), true)

/-- Go 1.27.0 encoding/base64/base64.go:600–614. -/
def assemble64 (a b c d e f g h : Byte) : BitVec 64 × Bool :=
  if a ||| b ||| c ||| d ||| e ||| f ||| g ||| h == 255 then (0, false)
  else ((a.zeroExtend 64 <<< 58) ||| (b.zeroExtend 64 <<< 52) |||
    (c.zeroExtend 64 <<< 46) ||| (d.zeroExtend 64 <<< 40) |||
    (e.zeroExtend 64 <<< 34) ||| (f.zeroExtend 64 <<< 28) |||
    (g.zeroExtend 64 <<< 22) ||| (h.zeroExtend 64 <<< 16), true)

theorem assemble32_invalid (a b c d : Byte)
    (invalid : a ||| b ||| c ||| d = 255) :
    assemble32 a b c d = (0, false) := by
  simp [assemble32, invalid]

theorem assemble64_invalid (a b c d e f g h : Byte)
    (invalid : a ||| b ||| c ||| d ||| e ||| f ||| g ||| h = 255) :
    assemble64 a b c d e f g h = (0, false) := by
  simp [assemble64, invalid]

theorem assemble32_last (d : Byte) (valid : d ≠ 255#8) :
    assemble32 0 0 0 d = (d.zeroExtend 32 <<< 8, true) := by
  simp [assemble32, valid]

theorem assemble64_last (h : Byte) (valid : h ≠ 255#8) :
    assemble64 0 0 0 0 0 0 0 h = (h.zeroExtend 64 <<< 16, true) := by
  simp [assemble64, valid]

end GoLean.Encoding.Base64
