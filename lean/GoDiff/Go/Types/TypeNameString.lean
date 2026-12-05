import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeNameString

open GoLean.Go.Types.TypeNameString

private def decode : List Int → IO (Option String × List Int)
  | size :: raw =>
    pure (if size < 0 then none else
      some (String.ofList ((raw.take size.toNat).map fun point => Char.ofNat point.toNat)),
      raw.drop size.toNat)
  | _ => throw (IO.userError "incomplete type-name text")

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [-1] => pure none
    | id :: occupant :: present :: basic :: param :: alias :: any :: raw => do
      let (name, tail) ← decode raw
      let (path, tail) ← decode tail
      let (params, tail) ← decode tail
      let (body, rest) ← decode tail
      if !rest.isEmpty then throw (IO.userError "extra type-name metadata")
      let typ := if present == 0 then none else
        some ⟨basic == 1, param == 1, alias == 1, params.getD "", body.getD ""⟩
      pure (some ⟨id.toNat, name.getD "", path.map (fun p =>
        ⟨p, if occupant < 0 then none else some occupant.toNat⟩), typ, any == 1⟩)
    | _ => throw (IO.userError "incomplete type name")
  return match typeNameString input with
  | .error () => "panic"
  | .ok name => name
