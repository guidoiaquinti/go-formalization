import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ConstString

open GoLean.Go.Types.ConstString

private def decode (raw : List Int) : IO (Option String × List Int) :=
  match raw with
  | size :: tail =>
    let text := String.ofList ((tail.take size.toNat).map fun point => Char.ofNat point.toNat)
    pure (if size < 0 then none else some text, tail.drop size.toNat)
  | _ => throw (IO.userError "incomplete text")

def main : IO Unit := runTuple fun row => do
  let constant ← match row with
    | [-1] => pure none
    | id :: occupant :: raw => do
      let (name, tail) ← decode raw
      let (path, rest) ← decode tail
      let (text, final) ← decode rest
      if !final.isEmpty then throw (IO.userError "extra constant metadata")
      pure (some ⟨id.toNat, name.getD "", path.map (fun p =>
        ⟨p, if occupant < 0 then none else some occupant.toNat⟩), text⟩)
    | _ => throw (IO.userError "incomplete constant")
  return match constString constant with
  | .error () => "panic"
  | .ok text => text
