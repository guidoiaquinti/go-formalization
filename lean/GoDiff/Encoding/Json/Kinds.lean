import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Kinds

open GoLean.Encoding.Json.Kinds

def main : IO Unit := runTuple fun row => do
  let [kind, allow, quoted] := row | throw (IO.userError "expected kind and two flags")
  let unique := if mapKeyWithUniqueRepresentation kind.toNat (allow != 0) then "1" else "0"
  return s!"{unique}|{stringOrNumberKind (quoted != 0)}"
