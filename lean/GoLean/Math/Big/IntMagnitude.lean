import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Math.Big.IntMagnitude

abbrev Bytes := List (BitVec 8)

private def fixedBytes (n width : Nat) : Bytes :=
  (GoLean.Encoding.Binary.putWord true width n (List.replicate width 0)).2

private def width (n : Nat) : Nat :=
  if n == 0 then 0 else (n.log2+8)/8

/-- Go 1.27.0 math/big/int.go:108–124. The word slice is little-endian. -/
def bits (stored : List Nat) : List Nat := stored

def setBits (words : List Nat) : List Nat :=
  (words.reverse.dropWhile (· == 0)).reverse

def wordsMagnitude (wordBits : Nat) (words : List Nat) : Nat :=
  words.foldr (fun word rest => word + 2^wordBits*rest) 0

/-- Go 1.27.0 math/big/int.go:601–626. The sign is independent of magnitude bytes. -/
def setBytes (raw : Bytes) : Nat :=
  raw.foldl (fun n byte => n*256+byte.toNat) 0

def bytes (n : Nat) : Bytes := fixedBytes n (width n)

def fillBytes (n count : Nat) : Bool × Bytes :=
  (width n ≤ count, fixedBytes n count)

theorem bits_identity (words : List Nat) : bits words = words := rfl
theorem setBits_high_zeros :
    setBits [9,0,11,0,0] = [9,0,11] := rfl
theorem setBytes_big_endian : setBytes [1,0] = 256 := rfl
theorem bytes_zero : bytes 0 = [] := rfl
theorem fillBytes_short : fillBytes 256 1 = (false,[0]) := rfl

end GoLean.Math.Big.IntMagnitude
