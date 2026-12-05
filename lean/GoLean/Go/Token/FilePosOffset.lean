namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/position.go:282–289, with debug disabled. -/
def fileFixOffset (size offset : Int) : Int := max (min size offset) 0

/-- Go 1.27.0 src/go/token/position.go:284–303. For registered
files, adding a clamped offset to the base fits in the native int. -/
def filePos (base size offset : Int) : Int :=
  base + fileFixOffset size offset

/-- Go 1.27.0 src/go/token/position.go:305–316. The signed
subtraction wraps at the machine word width before clamping. -/
def fileOffset (wordBits : Nat) (base size pos : Int) : Int :=
  let half : Int := 2 ^ (wordBits - 1)
  let diff := (pos - base + half) % (2 * half) - half
  fileFixOffset size diff

theorem filePos_negative (base size offset : Int) (negative : offset ≤ 0) :
    filePos base size offset = base := by
  have bounded : min size offset ≤ 0 := Int.le_trans (Int.min_le_right ..) negative
  simp [filePos, fileFixOffset, Int.max_eq_right bounded]

theorem filePos_inRange (base size offset : Int) (lower : 0 ≤ offset) (upper : offset ≤ size) :
    filePos base size offset = base + offset := by
  simp [filePos, fileFixOffset, Int.min_eq_right upper, Int.max_eq_left lower]

theorem fileOffset_wrappedMinimum :
    fileOffset 64 1 4 (-9223372036854775808) = 4 := by decide

theorem fileOffset_beforeStart :
    fileOffset 64 1 4 0 = 0 := by decide

theorem fileFixOffset_bounds (size offset : Int) (nonnegative : 0 ≤ size) :
    0 ≤ fileFixOffset size offset ∧ fileFixOffset size offset ≤ size := by
  exact ⟨Int.le_max_right .., Int.max_le.mpr ⟨Int.min_le_left .., nonnegative⟩⟩

theorem filePos_above (base size offset : Int) (sizeNonnegative : 0 ≤ size)
    (above : size ≤ offset) : filePos base size offset = base + size := by
  simp [filePos, fileFixOffset, Int.min_eq_left above, Int.max_eq_left sizeNonnegative]

theorem fileOffset_clampExample :
    fileOffset 64 11 12 15 = 4 ∧ fileOffset 64 11 12 24 = 12 := by decide

end GoLean.Go.Token
