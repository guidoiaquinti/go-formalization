import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandString

open GoLean.Go.Types.OperandString

private def text : List Int → IO (String × List Int)
  | size :: raw =>
    if size < 0 || raw.length < size.toNat then throw (IO.userError "invalid text length")
    else pure (String.ofList ((raw.take size.toNat).map fun c => Char.ofNat c.toNat), raw.drop size.toNat)
  | [] => throw (IO.userError "missing text length")

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [-1] => pure none
    | mode :: canonical :: kind :: emptySet :: raw => do
      let (expr, raw) ← text raw
      let (builtin, raw) ← text raw
      let (constant, raw) ← text raw
      let (typ, raw) ← text raw
      let (description, raw) ← text raw
      let (constraint, trailing) ← text raw
      if !trailing.isEmpty then throw (IO.userError "unexpected trailing fields")
      let view := match kind with
        | 0 => TypeView.missing
        | 1 => .untyped typ
        | 2 => .invalid
        | _ => .typed typ description constraint (emptySet == 1)
      pure (some ⟨mode.toNat, canonical == 1, if expr.isEmpty then none else some expr,
        builtin, constant, view⟩)
    | _ => throw (IO.userError "incomplete operand")
  return match render receiver with
  | .error () => "panic"
  | .ok value => String.intercalate "," (value.toUTF8.data.toList.map fun b => toString b.toNat)
