import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.VarString

open GoLean.Go.Types.VarString

private def decode : List Int → IO (Option String × List Int)
  | size :: raw =>
    pure (if size < 0 then none else
      some (String.ofList ((raw.take size.toNat).map fun point => Char.ofNat point.toNat)),
      raw.drop size.toNat)
  | _ => throw (IO.userError "incomplete variable metadata")

def main : IO Unit := runTuple fun row => do
  let object ← match row with
    | [-1] => pure none
    | id :: occupant :: field :: raw => do
      let (name, tail) ← decode raw
      let (path, rest) ← decode tail
      let (storedType, final) ← decode rest
      if !final.isEmpty then throw (IO.userError "extra variable metadata")
      pure (some ⟨id.toNat, name.getD "", path.map (fun p =>
        ⟨p, if occupant < 0 then none else some occupant.toNat⟩), storedType, field == 1⟩)
    | _ => throw (IO.userError "incomplete variable")
  return match varString object with
  | .error () => "panic"
  | .ok name => name
