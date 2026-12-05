import GoDiff.Math.Bits.Tuple
import GoLean.Errors.New

open GoLean.Errors

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by string bytes")
  let text ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let (first, next) := newError 0 text
  let (second, _) := newError next text
  let identity := if first.identity == second.identity then "same" else "distinct"
  return identity ++ String.join (first.text.map fun byte => " " ++ toString byte.toNat)
