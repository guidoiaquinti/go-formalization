import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.StreamOptions

open GoLean.Encoding.Json.StreamOptions

private def octets (xs : List Nat) := String.intercalate "," (xs.map toString)

private def bit (b : Bool) : String := if b then "1" else "0"

private def flags (pair : Bool × Bool) := bit pair.1 ++ bit pair.2

def main : IO Unit := runTuple fun row => do
  let [args, tail, indentPrefix, indent] := (row.drop 1).splitOn (-2) |
    throw (IO.userError "expected flags, unread bytes, indentPrefix and indent")
  let [isBuffer, use, reject, escape, on, peeked, eof] := args.map (· != 0) |
    throw (IO.userError "expected seven input flags")
  let tail := tail.map Int.toNat
  let (indentPrefix, indent) := setIndent (indentPrefix.map Int.toNat) (indent.map Int.toNat)
  return String.intercalate "|" [
    bit (newDecoder isBuffer), flags newEncoder, flags (useNumber use),
    flags (disallowUnknownFields reject), flags (setEscapeHTML escape on),
    octets indentPrefix, octets indent, octets (buffered tail),
    toString (inputOffset 1 peeked eof tail)]
