import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.NameFold

open GoLean.Encoding.Json.NameFold

private def octets (xs : List Nat) := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let [name, field, out] := (row.drop 5).splitOn (-2) |
    throw (IO.userError "expected name field and output prefix")
  let [rune, casing, insensitive, delimiter] := row.take 4 |
    throw (IO.userError "expected source rune and name metadata")
  let name := name.map Int.toNat
  let field := field.map Int.toNat
  let folded := matchFoldedName field name casing.toNat (insensitive != 0) (delimiter != 0)
  return String.intercalate "|" [
    toString (foldRune rune), octets (appendFoldedName (out.map Int.toNat) name),
    octets (foldName name), if folded then "1" else "0", toString (boolsCompare (insensitive != 0) (delimiter != 0))]
