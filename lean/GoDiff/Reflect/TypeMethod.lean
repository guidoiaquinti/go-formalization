import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeMethod

open GoLean.Reflect.TypeMethod

private def signature : List Int → IO (Signature × List Int)
  | variadic :: n :: m :: raw =>
    let inputs := raw.take n.toNat
    let outputData := raw.drop n.toNat
    let outputs := outputData.take m.toNat
    pure (⟨inputs.map Int.toNat, outputs.map Int.toNat, variadic == 1⟩, outputData.drop m.toNat)
  | _ => throw (IO.userError "incomplete method signature")

private def entries : Nat → List Int → IO (List Entry)
  | _, [] => pure []
  | fuel + 1, name :: raw => do
    let (sig, rest) ← signature raw
    return ⟨name.toNat, sig⟩ :: (← entries fuel rest)
  | _, _ => throw (IO.userError "incomplete method entry")

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | [0, 0, index] => pure (typeMethod (.interface fun _ => none) index)
    | 0 :: 1 :: index :: name :: path :: raw => do
      let (sig, _) ← signature raw
      pure (typeMethod (.interface fun i => if i == index then
        some ⟨name.toNat, path.toNat, index.toNat, false, sig⟩ else none) index)
    | 1 :: receiver :: index :: raw => do
      pure (typeMethod (.concrete receiver.toNat (← entries raw.length raw)) index)
    | _ => throw (IO.userError "invalid method profile")
  return match result with
  | .error () => "bounds panic"
  | .ok none => "zero"
  | .ok (some m) =>
    let sig := m.signature
    String.intercalate " " (([m.name, m.path, m.index, if m.hasFunction then 1 else 0,
      if sig.variadic then 1 else 0, sig.inputs.length, sig.outputs.length] ++
      sig.inputs ++ sig.outputs).map toString)
