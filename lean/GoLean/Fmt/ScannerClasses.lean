import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Fmt

private def scanSpaces : List (Int × Int) :=
  [(9,13), (0x20,0x20), (0x85,0x85), (0xa0,0xa0), (0x1680,0x1680),
   (0x2000,0x200a), (0x2028,0x2029), (0x202f,0x202f), (0x205f,0x205f), (0x3000,0x3000)]

private def inScanRanges (r : Int) : List (Int × Int) → Bool
  | [] => false
  | (lo, hi) :: rest => if r < lo then false else if r ≤ hi then true else inScanRanges r rest

/-- Go 1.27.0 fmt/scan.go:265–299. Negative int32 inputs retain Go's uint16 conversion. -/
def scanIsSpace (r : Int) : Bool :=
  if r ≥ 65536 then false else inScanRanges (r % 65536) scanSpaces

def scanNotSpace (r : Int) : Bool := !scanIsSpace r

private def indexFrom (data : List Nat) (r : Int) (offset : Nat) : Nat → Int
  | 0 => -1
  | fuel+1 =>
    if data.isEmpty then -1
    else
      let (head, width) := GoLean.Unicode.Utf8.decodeRuneInString data
      if (head : Int) == r then offset else indexFrom (data.drop width) r (offset+width) fuel

/-- Go 1.27.0 fmt/scan.go:468–475. Offsets count input bytes, including malformed ones. -/
def scanIndexRune (data : List Nat) (r : Int) : Int := indexFrom data r 0 data.length

/-- Go 1.27.0 fmt/scan.go:764–772. -/
def scanHasX (data : List Nat) : Bool := data.any fun b => b == 120 || b == 88

/-- Go 1.27.0 fmt/scan.go:883–895. -/
def scanHexDigit (r : Int) : Int × Bool :=
  if 48 ≤ r && r ≤ 57 then (r-48, true)
  else if 97 ≤ r && r ≤ 102 then (r-87, true)
  else if 65 ≤ r && r ≤ 70 then (r-55, true)
  else (-1, false)

theorem scanIsSpace_high (r : Int) (high : 65536 ≤ r) : scanIsSpace r = false := by
  simp [scanIsSpace, high]

theorem scanNotSpace_complement (r : Int) : scanNotSpace r = !scanIsSpace r := rfl

theorem scanIndexRune_empty (r : Int) : scanIndexRune [] r = -1 := rfl

theorem scanIndexRune_first (lead : Nat) (rest : List Nat) (r : Int)
    (matchHead : ((GoLean.Unicode.Utf8.decodeRuneInString (lead :: rest)).1 : Int) = r) :
    scanIndexRune (lead :: rest) r = 0 := by
  simp [scanIndexRune, indexFrom, matchHead]

theorem scanHasX_prepend (data : List Nat) (b : Nat) (marker : b = 120 ∨ b = 88) :
    scanHasX (b :: data) = true := by
  rcases marker with h | h <;> simp [h, scanHasX]

theorem scanHexDigit_decimal (r : Int) (lo : 48 ≤ r) (hi : r ≤ 57) :
    scanHexDigit r = (r - 48, true) := by
  simp [scanHexDigit, lo, hi]

end GoLean.Fmt
