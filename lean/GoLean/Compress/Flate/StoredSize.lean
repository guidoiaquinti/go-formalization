namespace GoLean.Compress.Flate

/-- Go 1.27.0 huffman_bit_writer.go:425–436 and deflate.go:46.
A nil slice has no length in this projection. Slice bytes are unread. -/
def storedSize (input : Option Nat) : Nat × Bool :=
  match input with
  | none => (0, false)
  | some length =>
    if length ≤ 65535 then ((length + 5) * 8, true) else (0, false)

/-- The 16-bit LEN field determines acceptance. An accepted block costs
eight tag and padding bits, two 16-bit length fields, and its payload. -/
theorem storedSize_header (length : Nat) :
    storedSize (some length) =
      if length < 2^16 then (8 + 16 + 16 + 8 * length, true) else (0, false) := by
  have limit : length ≤ 65535 ↔ length < 2^16 := by omega
  by_cases fits : length ≤ 65535
  · have size : (length + 5) * 8 = 8 + 16 + 16 + 8 * length := by omega
    simp [storedSize, fits, limit.mp fits, size]
  · simp [storedSize, fits, mt limit.mpr fits]

theorem storedSize_nil : storedSize none = (0, false) := rfl

end GoLean.Compress.Flate
