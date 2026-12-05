import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.PkgPathFor

open GoLean.Reflect.PkgPathFor

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [0] => pure none
    | 1 :: named :: present :: codePoints =>
      let path := String.ofList (codePoints.map fun point => Char.ofNat point.toNat)
      pure (some ⟨named == 1, if present == 1 then some path else none⟩)
    | _ => throw (IO.userError "expected descriptor flag and package metadata")
  return match pkgPathFor input with
  | .error () => "nil descriptor panic"
  | .ok path => "path:" ++ path
