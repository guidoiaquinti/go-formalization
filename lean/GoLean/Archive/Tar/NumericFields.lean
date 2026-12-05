import GoLean.Archive.Tar.StrconvPredicates

namespace GoLean.Archive.Tar

structure FieldResult where
  bytes : List Nat
  tooLong : Bool

private def octalBytes (width : Nat) (x : Nat) : List Nat :=
  let digits := (Nat.toDigits 8 x).map Char.toNat
  let content := List.replicate (width - digits.length - 1) 48 ++ digits
  (content ++ [0]).take width

/-- Go 1.27.0 archive/tar/strconv.go:176–190, for nonempty destination fields. -/
def formatOctal (wordWidth width : Nat) (x : Int) : FieldResult :=
  let fits := fitsInOctal wordWidth width x
  ⟨octalBytes width (if fits then x.toNat else 0), !fits⟩

private def binaryBytes (width : Nat) (x : Int) : List Nat :=
  (List.range width).map fun i =>
    let byte := ((x / 256 ^ (width - i - 1)) % 256).toNat
    if i = 0 then byte ||| 128 else byte

/-- Go 1.27.0 archive/tar/strconv.go:139–156, for nonempty destination fields. -/
def formatNumeric (wordWidth width : Nat) (x : Int) : FieldResult :=
  if fitsInOctal wordWidth width x then formatOctal wordWidth width x
  else if fitsInBase256 wordWidth width x then ⟨binaryBytes width x, false⟩
  else ⟨octalBytes width 0, true⟩

private def trimPadding (bytes : List Nat) : List Nat :=
  let padding := fun b : Nat => b == 0 || b == 32
  (((bytes.dropWhile padding).reverse).dropWhile padding).reverse

private def signedWord (value : Nat) : Int :=
  if value < 2^63 then value else (value : Int) - 2^64

/-- Go 1.27.0 archive/tar/strconv.go:158–174 on valid octal strings,
including padding, and values fitting uint64. -/
def parseOctal (bytes : List Nat) : Option Int :=
  let digits := (trimPadding bytes).takeWhile (· != 0)
  if digits.all (fun b => 48 ≤ b && b ≤ 55) then
    let value := digits.foldl (fun x digit => 8 * x + digit - 48) 0
    if value < 2^64 then some (signedWord value) else none
  else none

/-- Go 1.27.0 archive/tar/strconv.go:96–137 on valid bounded metadata fields.
The binary case interprets the bits following the signal bit as a signed word. -/
def parseNumeric (bytes : List Nat) : Option Int :=
  match bytes with
  | [] => parseOctal []
  | first :: rest =>
    if first < 128 then parseOctal bytes else
      let start : Int := if first < 192 then (first : Int) - 128 else (first : Int) - 256
      let value := rest.foldl (fun x (b : Nat) => 256 * x + Int.ofNat b) start
      if -(2^63) ≤ value ∧ value < 2^63 then some value else none

theorem formatOctal_zero_fallback (w n : Nat) (x : Int)
    (fails : fitsInOctal w n x = false) :
    formatOctal w n x = ⟨octalBytes n 0, true⟩ := by simp [formatOctal, fails]

theorem formatNumeric_octal (w n : Nat) (x : Int)
    (fits : fitsInOctal w n x = true) :
    formatNumeric w n x = formatOctal w n x := by simp [formatNumeric, fits]

theorem parseOctal_empty : parseOctal [] = some 0 := rfl
theorem parseOctal_one_padded : parseOctal [0, 32, 49, 32, 0] = some 1 := rfl
theorem parseNumeric_positive : parseNumeric [128, 1, 0] = some 256 := rfl
theorem parseNumeric_negative : parseNumeric [255, 255, 0] = some (-256) := rfl

end GoLean.Archive.Tar
