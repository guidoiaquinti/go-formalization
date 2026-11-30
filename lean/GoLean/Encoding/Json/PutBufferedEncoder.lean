namespace GoLean.Encoding.Json

structure BufferedEncoderReturn where
  output : Option Nat
  scratch : Option Nat
  strikes : Nat
  previousLength : Nat

/-- Models the returned buffer headers and utilization history.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L56-L88 -/
def putBufferedEncoder (output scratch : Option Nat) (length strikes previous : Nat) :
    BufferedEncoderReturn :=
  let scratch := scratch.filter (· ≤ 65536)
  let capacity := output.getD 0
  if capacity ≤ 4096 || capacity / 4 ≤ length then
    ⟨output, scratch, 0, previous⟩
  else if strikes < 4 then
    ⟨output, scratch, strikes + 1, previous⟩
  else
    ⟨none, scratch, 0, length⟩

theorem putBufferedEncoder_discardsAfterFour (capacity length previous : Nat)
    (scratch : Option Nat) (large : 4096 < capacity) (underused : length < capacity / 4) :
    putBufferedEncoder (some capacity) scratch length 4 previous =
      ⟨none, scratch.filter (· ≤ 65536), 0, length⟩ := by
  simp [putBufferedEncoder, Nat.not_le.mpr large, Nat.not_le.mpr underused]

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L63-L65 -/
def exportPutBufferedEncoder (output scratch : Option Nat) (length strikes previous : Nat) :
    BufferedEncoderReturn :=
  putBufferedEncoder output scratch length strikes previous

theorem exportPutBufferedEncoder_forwards (output scratch : Option Nat)
    (length strikes previous : Nat) :
    exportPutBufferedEncoder output scratch length strikes previous =
      putBufferedEncoder output scratch length strikes previous := rfl

end GoLean.Encoding.Json
