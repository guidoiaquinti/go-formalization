import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NamedString

open GoLean.Go.Types.NamedString

private def bytes : List Int → IO (Bytes × List Int)
  | size :: raw =>
    if size < 0 || raw.length < size.toNat then throw (IO.userError "bad text length")
    else pure ((raw.take size.toNat).map Int.toNat, raw.drop size.toNat)
  | [] => throw (IO.userError "missing text length")

private def fields : Nat → List Int → IO (List Bytes × List Int)
  | 0, raw => pure ([], raw)
  | n+1, raw => do
    let (value, raw) ← bytes raw
    let (rest, tail) ← fields n raw
    return (value :: rest, tail)

private def groups : Nat → List Int → IO (List ParamGroup)
  | 0, [] => pure []
  | n+1, count :: raw => do
    let (names, raw) ← fields count.toNat raw
    let (bound, raw) ← bytes raw
    return (names, bound) :: (← groups n raw)
  | _, _ => throw (IO.userError "incomplete type parameters")

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [-1] => pure none
    | tag :: count :: raw => do
      let (path, raw) ← bytes raw
      let (name, raw) ← bytes raw
      let suffix ← if tag = 0 then pure Suffix.plain
        else if tag = 1 then do
          let (args, trailing) ← fields count.toNat raw
          if !trailing.isEmpty then throw (IO.userError "extra fields")
          pure (.instantiated args)
        else Suffix.generic <$> groups count.toNat raw
      pure (some ⟨path, name, suffix⟩)
    | _ => throw (IO.userError "expected named type fields")
  return match render receiver with
  | .error () => "panic"
  | .ok text => String.intercalate "," (text.map toString)
