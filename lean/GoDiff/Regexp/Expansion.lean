import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Expansion

open GoLean.Regexp

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def pairs : List Int → List (Int × Int)
  | a :: b :: rest => (a, b) :: pairs rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let matchLength :: templateLength :: data := row
    | throw (IO.userError "expected capture count and template length")
  let captures := pairs (data.take matchLength.toNat)
  let rest := data.drop matchLength.toNat
  let template := (rest.take templateLength.toNat).map Int.toNat
  let nonASCII := (rest.drop templateLength.toNat).map Int.toNat
  let unicodeName : Nat → Bool := fun rune =>
    (65 ≤ rune && rune ≤ 90) || (97 ≤ rune && rune ≤ 122) || (48 ≤ rune && rune ≤ 57) || nonASCII.contains rune
  let names := [[], [110], [110], [120], [48,49]]
  let source := [65, 66, 67, 68, 0, 255, 0xc3, 0xa9]
  let destination := [240, 241]
  let parsed := extract unicodeName template
  let direct := expand unicodeName ⟨names, captures, some source, source.reverse⟩ destination template
  return s!"{bytes parsed.name} {parsed.number} {bytes parsed.rest} {if parsed.valid then 1 else 0} | {bytes (regexpExpand unicodeName names captures destination template (some source))} | {bytes (regexpExpandString unicodeName names captures destination template source)} | {bytes direct}"
