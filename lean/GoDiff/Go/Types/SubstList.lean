import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SubstList

open GoLean.Go.Types.SubstList

def main : IO Unit := runTuple fun row => do
  let length :: rest := row | throw (IO.userError "missing substitution list length")
  let input := (rest.take length.toNat).map Int.toNat
  let script := (rest.drop length.toNat).map fun code =>
    if code < 0 then Decision.panic else
      if code = 0 then Decision.keep else Decision.replace code.toNat
  let (trace, result) := substList 0 input script
  let showList := fun xs : List Nat => String.intercalate "," (xs.map toString)
  let renderedTrace := showList trace ++ ":"
  return match result with
  | .error () => renderedTrace ++ "panic"
  | .ok none => renderedTrace ++ "nil"
  | .ok (some (storage, values)) =>
    renderedTrace ++ (if storage = 0 then "alias:" else "separate:") ++ showList values
