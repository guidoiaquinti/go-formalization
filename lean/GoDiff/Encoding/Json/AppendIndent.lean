import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.AppendIndent

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let flag :: sz :: p :: d :: rest := row | throw (IO.userError "expected append-indent fixture")
  let bytes := rest.map Int.toNat
  let source := bytes.take sz.toNat
  let bytes := bytes.drop sz.toNat
  let pfx := bytes.take p.toNat
  let bytes := bytes.drop p.toNat
  let unitBytes := bytes.take d.toNat
  let formatted : Except Unit (List Nat) :=
    if flag == 1 then .ok (bytes.drop d.toNat) else .error ()
  let (out, result) := appendIndent [80, 10, 32] source pfx unitBytes formatted
  let status := if result.isOk then "ok" else "error"
  return status ++ " " ++ String.intercalate "," (out.map toString)
