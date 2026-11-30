import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.WhitespaceOptions

open GoLean.Encoding.Json.WhitespaceOptions

private def flag (x : Int) : Option Bool :=
  if x == 0 then none else some (x == 2)

private def renderFlag : Option Bool → String
  | none => "0"
  | some false => "1"
  | some true => "2"

private def octets (xs : List Nat) := String.intercalate "," (xs.map toString)

private def options (flags indentation indentPrefix : List Int) : IO Options := do
  let [m, colon, comma, ind] := flags | throw (IO.userError "invalid option flags")
  return ⟨flag m, flag colon, flag comma, ind == 1, indentation.map Int.toNat, indentPrefix.map Int.toNat⟩

def main : IO Unit := runTuple fun row => do
  let [a, ai, ap, b, bi, bp] := (row.drop 2).splitOn (-2) |
    throw (IO.userError "invalid whitespace options row")
  let a ← options a ai ap
  let b ← options b bi bp
  let s := initializeMultiline a
  return String.intercalate "|" [
    renderFlag s.multiline, renderFlag s.afterColon, renderFlag s.afterComma,
    if s.indentPresent then "1" else "0", octets s.indent, octets s.indentPrefix,
    if changedWhitespace a b then "1" else "0"]
