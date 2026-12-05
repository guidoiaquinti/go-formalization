namespace GoLean.Encoding.ASN1

structure BitString where
  bytes : List Nat
  length : Nat

/-- Go 1.27.0 asn1.go:170–178. The declared length fits the byte slice. -/
def bitStringAt (s : BitString) (i : Int) : Nat :=
  if i < 0 || i.toNat ≥ s.length then 0
  else (s.bytes[i.toNat / 8]?.getD 0) / 2^(7-i.toNat%8) % 2

private def shiftBytes (padding last : Nat) : List Nat → List Nat
  | [] => []
  | b :: rest =>
    (last * 2^(8-padding) % 256 + b / 2^padding) :: shiftBytes padding b rest

/-- Go 1.27.0 asn1.go:181–195. The Boolean records storage reuse. -/
def bitStringRightAlign (s : BitString) : List Nat × Bool :=
  if s.length % 8 = 0 || s.bytes.isEmpty then (s.bytes, true)
  else (shiftBytes (8-s.length%8) 0 s.bytes, false)

/-- Go 1.27.0 asn1.go:198–213. Each input number represents one byte. -/
def parseBitString : List Nat → Except String BitString
  | [] => .error "zero length BIT STRING"
  | padding :: bytes =>
    if padding > 7 || (bytes.isEmpty && padding != 0) ||
        bytes.getLast?.getD 0 % 2^padding != 0 then
      .error "invalid padding bits in BIT STRING"
    else .ok ⟨bytes, bytes.length*8-padding⟩

theorem bitStringAt_negative (s : BitString) (i : Int) (h : i < 0) :
    bitStringAt s i = 0 := by simp [bitStringAt, h]

theorem bitStringRightAlign_aligned (s : BitString) (h : s.length % 8 = 0) :
    bitStringRightAlign s = (s.bytes, true) := by simp [bitStringRightAlign, h]

theorem parseBitString_emptyValue : (parseBitString [0]).map BitString.length = .ok 0 := rfl

end GoLean.Encoding.ASN1
