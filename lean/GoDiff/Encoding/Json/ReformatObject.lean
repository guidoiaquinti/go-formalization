import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ReformatObject

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let comma :: colon :: multi :: dup :: depth :: raw := row
    | throw (IO.userError "expected options and object bytes")
  let reject : ReformatContainer := fun out _ _ => (out, 0, 2)
  let scalar : ReformatContainer := fun out input d => reformatValue {} out input d reject reject
  let (out, n, status) := reformatObject [112, 58] (raw.map Int.toNat) depth.toNat
    (comma == 1) (colon == 1) (multi == 1) (dup == 1) scalar
  return s!"{n}|{status}|{String.intercalate "," (out.map toString)}"
