import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.LabelString

open GoLean.Go.Types.LabelString

private def decode : List Int → IO (Option String × List Int)
  | size :: raw =>
    pure (if size < 0 then none else
      some (String.ofList ((raw.take size.toNat).map fun point => Char.ofNat point.toNat)),
      raw.drop size.toNat)
  | _ => throw (IO.userError "incomplete label metadata")

def main : IO Unit := runTuple fun row => do
  let label ← match row with
    | [-1] => pure none
    | id :: occupant :: raw => do
      let (name, tail) ← decode raw
      let (path, rest) ← decode tail
      let (storedType, final) ← decode rest
      if !final.isEmpty then throw (IO.userError "extra label metadata")
      pure (some ⟨id.toNat, name.getD "", path.map (fun p =>
        ⟨p, if occupant < 0 then none else some occupant.toNat⟩), storedType⟩)
    | _ => throw (IO.userError "incomplete label")
  return match labelString label with
  | .error () => "panic"
  | .ok name => name
