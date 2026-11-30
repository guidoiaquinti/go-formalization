import GoLean.Strings.EqualFold
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Encoding.Json.NameFold

open GoLean.Unicode.Utf8 (decodeRuneInString appendRune)
open GoLean.Strings (equalFold equalFoldSuccessor)

private def follow : Nat → Nat → Nat
  | 0, rune => rune
  | fuel + 1, rune =>
    let next := equalFoldSuccessor rune
    if next ≤ rune then next else follow fuel next

/-- The pinned simple-fold orbit contains at most four runes. -/
def foldRune (rune : Int) : Int :=
  if rune < 0 then rune else Int.ofNat (follow 4 rune.toNat)

private def appendFolded : Nat → List Nat → List Nat → List Nat
  | 0, out, _ => out
  | _ + 1, out, [] => out
  | fuel + 1, out, b :: bs =>
    if b < 128 then
      let out := if b == 45 || b == 95 then out
        else out ++ [if 97 ≤ b && b ≤ 122 then b - 32 else b]
      appendFolded fuel out bs
    else
      let (rune, size) := decodeRuneInString (b :: bs)
      appendFolded fuel (appendRune out (foldRune (Int.ofNat rune))) ((b :: bs).drop size)

def appendFoldedName (out name : List Nat) : List Nat :=
  appendFolded name.length out name

def foldName (name : List Nat) : List Nat := appendFoldedName [] name

def matchFoldedName (field name : List Nat) (casing : Nat) (caseInsensitive strictDelimiter : Bool) : Bool :=
  (casing == 1 || (caseInsensitive && casing != 2)) &&
    (!strictDelimiter || equalFold name field)

def boolsCompare (a b : Bool) : Int :=
  if !a && b then -1 else if a && !b then 1 else 0

theorem foldRune_negative : foldRune (-1) = -1 := rfl
theorem appendFoldedName_ascii : appendFoldedName [120] [97,45,98,95] = [120,65,66] := rfl
theorem foldName_ascii : foldName [95,120,45,89] = [88,89] := rfl
theorem matchFoldedName_strict (field name : List Nat) (a b : Bool) :
    matchFoldedName field name 2 a b = false := by cases a <;> rfl
theorem boolsCompare_falseTrue : boolsCompare false true = -1 := rfl

end GoLean.Encoding.Json.NameFold
