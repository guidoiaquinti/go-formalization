import GoLean.Archive.Tar.FormatFlags

namespace GoLean.Archive.Tar

private def fieldBits (width : Nat) (n : Int) (factor : Nat) : Nat :=
  ((BitVec.ofInt width (n - 1)) * (BitVec.ofNat width factor)).toNat

/-- Go 1.27.0 archive/tar/strconv.go:88–91. A shift of at least 64 gives
zero in the typed int64 comparisons. Width controls the Go uint count. -/
def fitsInBase256 (width : Nat) (n x : Int) : Bool :=
  if n ≥ 9 then true else
    let bits := fieldBits width n 8
    if bits ≥ 64 then false else
      let limit : Int := 2 ^ bits
      decide (-limit ≤ x ∧ x < limit)

/-- Go 1.27.0 archive/tar/strconv.go:192–195. The sign check precedes the
width shortcut. -/
def fitsInOctal (width : Nat) (n x : Int) : Bool :=
  if x < 0 then false else if n ≥ 22 then true else
    let bits := fieldBits width n 3
    if bits ≥ 63 then false else decide (x < (2 : Int) ^ bits)

/-- Go 1.27.0 archive/tar/strconv.go:16–18. -/
def hasNUL (bytes : List Nat) : Bool := bytes.contains 0

/-- Go 1.27.0 archive/tar/strconv.go:32–43. Non-ASCII UTF-8 bytes and
malformed bytes cannot decode to ASCII runes, so the byte filter preserves
exactly the same nonzero ASCII subsequence as Go's rune loop. -/
def toASCII (bytes : List Nat) : List Nat :=
  if isASCII bytes then bytes else bytes.filter fun b => b != 0 && b < 128

theorem fitsInBase256_wide (width : Nat) (n x : Int) (wide : n ≥ 9) :
    fitsInBase256 width n x = true := by simp [fitsInBase256, wide]

theorem fitsInOctal_negative (width : Nat) (n x : Int) (negative : x < 0) :
    fitsInOctal width n x = false := by simp [fitsInOctal, negative]

theorem hasNUL_zero (bytes : List Nat) : hasNUL (0 :: bytes) = true := rfl

theorem toASCII_keeps_ascii (bytes : List Nat) (ascii : isASCII bytes = true) :
    toASCII bytes = bytes := by simp [toASCII, ascii]

end GoLean.Archive.Tar
