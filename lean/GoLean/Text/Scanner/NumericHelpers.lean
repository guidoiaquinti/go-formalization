import Init.Data.BitVec.Lemmas

namespace GoLean.Text.Scanner

/-- Go 1.27.0 text/scanner/scanner.go:362–364. The OR operates on a rune,
which is a signed 32-bit Go value. -/
def lower (r : BitVec 32) : BitVec 32 := r ||| 32

def isDecimal (r : BitVec 32) : Bool := r.toInt ≥ 48 && r.toInt ≤ 57

def isHex (r : BitVec 32) : Bool :=
  let folded := (lower r).toInt
  isDecimal r || (folded ≥ 97 && folded ≤ 102)

/-- Go 1.27.0 text/scanner/scanner.go:485–496 and 538–545. -/
def litname (r : BitVec 32) : String :=
  match r.toInt with
  | 120 => "hexadecimal literal"
  | 111 | 48 => "octal literal"
  | 98 => "binary literal"
  | _ => "decimal literal"

def digitVal (r : BitVec 32) : Int :=
  let folded := (lower r).toInt
  if isDecimal r then r.toInt-48
  else if folded ≥ 97 && folded ≤ 102 then folded-87
  else 16

private inductive SeparatorState where
  | other | digit | separator
  deriving BEq

private def separatorLoop (hex : Bool) (atIndex : Nat) (prev : SeparatorState) :
    List Nat → Int
  | [] => if prev == .separator then Int.ofNat atIndex-1 else -1
  | b::tail =>
    let r := BitVec.ofNat 32 b
    if b == 95 then
      if prev != .digit then Int.ofNat atIndex else separatorLoop hex (atIndex+1) .separator tail
    else if isDecimal r || (hex && isHex r) then separatorLoop hex (atIndex+1) .digit tail
    else if prev == .separator then Int.ofNat atIndex-1
    else separatorLoop hex (atIndex+1) .other tail

/-- Go 1.27.0 text/scanner/scanner.go:499–536. Input is a Go string
represented as bytes, so offsets count bytes. -/
def invalidSep (bytes : List Nat) : Int :=
  match bytes with
  | 48::b::tail =>
    let p := (lower (BitVec.ofNat 32 b)).toNat
    if p == 120 || p == 111 || p == 98 then separatorLoop (p == 120) 2 .digit tail
    else separatorLoop false 0 .other bytes
  | _ => separatorLoop false 0 .other bytes

theorem lower_asciiA : lower 65 = 97 := rfl
theorem isDecimal_afterNine : isDecimal 58 = false := rfl
theorem isHex_upperF : isHex 70 = true := rfl
theorem digitVal_G : digitVal 71 = 16 := rfl
theorem litname_legacyOctal : litname 48 = "octal literal" := rfl
theorem invalidSep_prefix : invalidSep [48,88,95,65] = -1 := rfl

end GoLean.Text.Scanner
