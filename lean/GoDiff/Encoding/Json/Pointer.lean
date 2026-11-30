import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Pointer

open GoLean.Encoding.Json.Pointer

private def octets (xs : List Nat) := String.intercalate "," (xs.map toString)

private def bit (value : Bool) : String := if value then "1" else "0"

def main : IO Unit := runTuple fun row => do
  let [p, child, token] := (row.drop 3).splitOn (-2) |
    throw (IO.userError "expected pointer, child and token")
  let [p, child, token] := [p, child, token].map (List.map Int.toNat) |
    throw (IO.userError "invalid pointer fixture")
  let ts := tokens p
  let first := resumeTokens p row[0]!.toNat
  let second := resumeTokens first.remainder row[1]!.toNat
  let third := resumeTokens second.remainder (second.remainder.length + 1)
  let fourth := resumeTokens third.remainder (third.remainder.length + 1)
  let renderTokens (xs : List (List Nat)) := toString xs.length ++ ":" ++ String.intercalate ";" (xs.map octets)
  return String.intercalate "|" [
    bit (isValid p), bit (contains p child), octets (parent p), octets (lastToken p),
    octets (appendToken p token), renderTokens ts, renderTokens first.yielded,
    octets (unescapePointerToken token), octets (appendEscapePointerName child token),
    renderTokens second.yielded, renderTokens third.yielded, renderTokens fourth.yielded]
