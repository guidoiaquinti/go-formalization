namespace GoLean.Compress.Bzip2

/-- Go 1.27.0, src/compress/bzip2/move_to_front.go:39–48.
Returns the selected byte and the overwritten slice contents. None denotes
an index panic before the slice is modified. -/
def mtfDecode (symbols : List UInt8) (index : Int) : Option (UInt8 × List UInt8) :=
  if index < 0 then none
  else
    symbols[index.toNat]?.map fun symbol =>
      (symbol, symbol :: symbols.take index.toNat ++ symbols.drop (index.toNat + 1))

theorem mtfDecode_front (symbols : List UInt8) (index : Int) (symbol : UInt8)
    (nonnegative : 0 ≤ index) (selected : symbols[index.toNat]? = some symbol) :
    (mtfDecode symbols index).map (fun (_, updated) => updated.head?) = some (some symbol) := by
  simp [mtfDecode, Int.not_lt.mpr nonnegative, selected]

theorem mtfDecode_negative (symbols : List UInt8) (index : Int) (negative : index < 0) :
    mtfDecode symbols index = none := by simp [mtfDecode, negative]

/-- Go 1.27.0, src/compress/bzip2/move_to_front.go:18–23.
The successful result carries the original slice contents and nil state. -/
def newMTFDecoder (symbols : Option (List UInt8)) : Option (Option (List UInt8)) :=
  if (symbols.getD []).length > 256 then none else some symbols

theorem newMTFDecoder_valid (symbols : Option (List UInt8))
    (valid : (symbols.getD []).length ≤ 256) : newMTFDecoder symbols = some symbols := by
  simp [newMTFDecoder, Nat.not_lt.mpr valid]

/-- Go 1.27.0, src/compress/bzip2/move_to_front.go:27–37.
None denotes an invalid length panic. -/
def newMTFDecoderWithRange (size : Int) : Option (List UInt8) :=
  if size < 0 || size > 256 then none
  else some ((List.range size.toNat).map Nat.toUInt8)

theorem newMTFDecoderWithRange_valid (size : Int) (lo : 0 ≤ size) (hi : size ≤ 256) :
    (newMTFDecoderWithRange size).map List.length = some size.toNat := by
  simp [newMTFDecoderWithRange, Int.not_lt.mpr lo, Int.not_lt.mpr hi]

/-- Go 1.27.0, src/compress/bzip2/move_to_front.go:51–53. -/
def mtfFirst (symbols : List UInt8) : Option UInt8 := symbols.head?

theorem mtfFirst_cons (head : UInt8) (tail : List UInt8) :
    mtfFirst (head :: tail) = some head := rfl

end GoLean.Compress.Bzip2
