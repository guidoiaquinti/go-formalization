import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Doc.Comment

private def letterDigitMask : BitVec 128 :=
  (((1 <<< 26) - 1) <<< 65) |||
  (((1 <<< 26) - 1) <<< 97) |||
  (((1 <<< 10) - 1) <<< 48)

private def byteMask (bytes : List Nat) : BitVec 128 :=
  bytes.foldl (fun mask byte => mask ||| (1 <<< byte)) 0

/-- The two shifts act on uint64 words. The high-half shift count is
subtracted at byte width, as in the pinned Go implementation. -/
private def inBitmap (mask : BitVec 128) (c : BitVec 8) : Bool :=
  (((1 : BitVec 64) <<< c) &&& mask.extractLsb' 0 64) |||
    (((1 : BitVec 64) <<< (c - 64)) &&& mask.extractLsb' 64 64) != 0

/-- Go 1.27.0, src/go/doc/comment/parse.go:1075. -/
def isHost (c : BitVec 8) : Bool :=
  inBitmap (letterDigitMask ||| byteMask [95, 64, 45, 46, 91, 93, 58]) c

/-- Go 1.27.0, src/go/doc/comment/parse.go:1098. -/
def isPunct (c : BitVec 8) : Bool :=
  inBitmap (byteMask [46, 44, 58, 59, 63, 33]) c

/-- Go 1.27.0, src/go/doc/comment/parse.go:1116. -/
def isPath (c : BitVec 8) : Bool :=
  inBitmap (letterDigitMask |||
    byteMask [36, 39, 40, 41, 42, 43, 38, 35, 61, 64, 126, 95, 47, 45, 91, 93, 123, 125, 37]) c

private def isLetterOrDigit (c : BitVec 8) : Bool :=
  (65 ≤ c && c ≤ 90) || (97 ≤ c && c ≤ 122) || (48 ≤ c && c ≤ 57)

private def asciiMember (c : BitVec 8) (chars : String) : Bool :=
  chars.toList.any (fun ch => ch.toNat == c.toNat)

theorem isHost_spec : ∀ c : BitVec 8,
    isHost c = (isLetterOrDigit c || asciiMember c "_@-.[]:") := by
  decide +kernel

theorem isPunct_spec : ∀ c : BitVec 8,
    isPunct c = asciiMember c ".,:;?!" := by
  decide +kernel

theorem isPath_spec : ∀ c : BitVec 8,
    isPath c = (isLetterOrDigit c || asciiMember c "$'()*+&#=@~_/-[]{}%") := by
  decide +kernel

end GoLean.Go.Doc.Comment
