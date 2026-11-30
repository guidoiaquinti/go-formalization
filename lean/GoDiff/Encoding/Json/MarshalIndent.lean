import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalIndent

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let flag :: size :: prefixSize :: indentSize :: rest := row
    | throw (IO.userError "expected marshal result")
  let bytes := rest.map Int.toNat
  let raw := bytes.take size.toNat
  let bytes := bytes.drop size.toNat
  let pfx := bytes.take prefixSize.toNat
  let bytes := bytes.drop prefixSize.toNat
  let unitBytes := bytes.take indentSize.toNat
  let body := bytes.drop indentSize.toNat
  let encoded : Except String (List Nat) := if flag == 0 then .error "encode" else .ok raw
  let format (b p d : List Nat) : Except String (List Nat) :=
    if b != raw || p != pfx || d != unitBytes then .error "wrong format arguments"
    else if flag == 2 then .error "format" else .ok body
  match marshalIndent encoded format pfx unitBytes with
  | .error err => return err
  | .ok out => return "ok " ++ String.intercalate "," (out.map toString)
