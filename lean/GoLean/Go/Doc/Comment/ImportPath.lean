import GoLean.Unicode.Utf8.ValidString

namespace GoLean.Go.Doc.Comment

private def importMask : Nat :=
  ((2^26 - 1) <<< 65) ||| ((2^26 - 1) <<< 97) ||| ((2^10 - 1) <<< 48) |||
  (1 <<< 45) ||| (1 <<< 46) ||| (1 <<< 126) ||| (1 <<< 95) ||| (1 <<< 43)

/-- Go 1.27.0, src/go/doc/comment/parse.go:1243–1260. Each shift has a
64-bit result. The second shift count is computed as a byte. -/
def importPathOK (b : BitVec 8) : Bool :=
  (((1#64 <<< b.zeroExtend 64) &&& BitVec.ofNat 64 importMask) |||
   ((1#64 <<< (b - 64#8).zeroExtend 64) &&& BitVec.ofNat 64 (importMask >>> 64))) != 0#64

def allowedImportByte (b : BitVec 8) : Bool :=
  (65#8 ≤ b && b ≤ 90#8) || (97#8 ≤ b && b ≤ 122#8) ||
  (48#8 ≤ b && b ≤ 57#8) || b == 45#8 || b == 46#8 ||
  b == 126#8 || b == 95#8 || b == 43#8

set_option maxRecDepth 8192 in
set_option maxHeartbeats 800000 in
private theorem importByteRange :
    ((List.range 256).all fun n => importPathOK (BitVec.ofNat 8 n) ==
      allowedImportByte (BitVec.ofNat 8 n)) = true := by
  decide +kernel

theorem importPathOK_spec (b : BitVec 8) :
    importPathOK b = allowedImportByte b := by
  have within : b.toNat ∈ List.range 256 := List.mem_range.mpr b.isLt
  have agrees := List.all_eq_true.mp importByteRange b.toNat within
  simpa using agrees

/-- Go 1.27.0, src/go/doc/comment/parse.go:1231–1241. -/
def validImportPathElem (elem : List (BitVec 8)) : Bool :=
  if elem.isEmpty || elem.head? == some 46#8 || elem.getLast? == some 46#8 then
    false
  else
    elem.all importPathOK

theorem validImportPathElem_spec (elem : List (BitVec 8)) :
    validImportPathElem elem = true ↔
      elem ≠ [] ∧ elem.head? ≠ some 46#8 ∧ elem.getLast? ≠ some 46#8 ∧
      ∀ b ∈ elem, allowedImportByte b = true := by
  simp [validImportPathElem, importPathOK_spec, and_assoc]

private def doubledSlash : List (BitVec 8) → Bool
  | first :: second :: rest =>
    (first == 47#8 && second == 47#8) || doubledSlash (second :: rest)
  | _ => false

/-- Go 1.27.0, src/go/doc/comment/parse.go:1203–1229. On valid UTF-8,
a slash rune is exactly one ASCII byte, so byte splitting locates the
same component boundaries as Go's rune loop. -/
def validImportPath (wordWidth : Nat) (path : List (BitVec 8)) : Bool :=
  if !(GoLean.Unicode.Utf8.validString wordWidth (path.map BitVec.toNat)) ||
     path.isEmpty || path.head? == some 45#8 || doubledSlash path ||
     path.getLast? == some 47#8 then
    false
  else
    (path.splitOn 47#8).all validImportPathElem

theorem validImportPath_spec (wordWidth : Nat) (path : List (BitVec 8)) :
    validImportPath wordWidth path = true ↔
      GoLean.Unicode.Utf8.validString wordWidth (path.map BitVec.toNat) = true ∧
      path ≠ [] ∧ path.head? ≠ some 45#8 ∧ doubledSlash path = false ∧
      path.getLast? ≠ some 47#8 ∧
      ∀ elem ∈ path.splitOn 47#8, validImportPathElem elem = true := by
  simp [validImportPath, and_assoc]

end GoLean.Go.Doc.Comment
