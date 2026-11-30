import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Wire.Diagnostics

open GoLean.Encoding.Json.Wire

private def render (xs : List Nat) := String.intercalate "," (xs.map toString)

private def format (e : InvalidText) :=
  String.intercalate ":" [render e.label, render e.what, render e.location]

def main : IO Unit := runTuple fun row => do
  let [raw, place, tag, literal, trailing] := (row.drop 2).splitOn (-2) |
    throw (IO.userError "expected diagnostic input, location, label, literal and suffix")
  let [data, place, tag, literal, trailing] := [raw, place, tag, literal, trailing].map (List.map Int.toNat) |
    throw (IO.userError "invalid diagnostic row")
  let (n, err) := consumeLiteral data literal
  return s!"{render (quoteRune data)}|{format (newInvalidCharacterError data place)}|{format (newInvalidEscapeSequenceError data)}|{render (invalidTextError ⟨tag,data,place⟩)}|{n}:{render err}|{render (trimSuffixString trailing)}"
