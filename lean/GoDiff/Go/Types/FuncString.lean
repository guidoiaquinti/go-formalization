import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.FuncString

open GoLean.Go.Types.FuncString
open GoLean.Go.Types.FunctionName (Receiver)

private def decode : List Int → IO (Option String × List Int)
  | size :: raw =>
    pure (if size < 0 then none else
      some (String.ofList ((raw.take size.toNat).map fun point => Char.ofNat point.toNat)),
      raw.drop size.toNat)
  | _ => throw (IO.userError "incomplete function metadata")

def main : IO Unit := runTuple fun row => do
  let function ← match row with
    | [-1] => pure none
    | kind :: raw => do
      let (name, tail) ← decode raw
      let (path, tail) ← decode tail
      let (receiver, tail) ← decode tail
      let (text, rest) ← decode tail
      if !rest.isEmpty then throw (IO.userError "extra function metadata")
      let recv : Receiver := if kind == 2 then .interfaceType
        else if kind == 3 then .rendered (receiver.getD "") 0
        else .absent
      pure (some ⟨name.getD "", path.map (fun p => ⟨"", p, []⟩), text.map (fun s => (recv, s))⟩)
    | _ => throw (IO.userError "incomplete function")
  return match funcString function with
  | .error () => "panic"
  | .ok name => name
