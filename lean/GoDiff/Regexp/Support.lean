import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Support

open GoLean.Regexp
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def words {α : Type} [ToString α] (xs : List α) : String :=
  "[" ++ String.intercalate "," (xs.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let [byte, before, after, cap, length, kind, repeatCount, runeA, runeB, runeC] := row
    | throw (IO.userError "expected regexp support fixture")
  let captures := if length < 0 then none else some ((List.range length.toNat).map Int.ofNat)
  let tree : Array Node := #[
    {op := kind.toNat, children := [1,2], runes := [runeA,runeB], minimum := repeatCount},
    {op := 3, runes := [runeA,runeB]},
    {op := 17, children := [3], minimum := repeatCount},
    {op := 3, runes := [runeC]}]
  return s!"{words specialInit} | {if special byte.toNat then 1 else 0} | {newLazyFlag before after} | {((regexpPad cap.toNat captures).map words).getD "nil"} | {minInputLen tree}"
