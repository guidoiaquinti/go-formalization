import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.Config

open GoLean.Encoding.Base64

private def standard : List Nat :=
  "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".toList.map Char.toNat

def main : IO Unit := runTuple fun row => do
  let [variant, padding] := row | throw (IO.userError "expected variant and padding")
  let config : Config := match variant with
    | 0 => ⟨standard, standard.contains, 61, false⟩
    | 1 =>
      let symbols := (List.range 64).map (· + 192)
      ⟨symbols, symbols.contains, -1, true⟩
    | _ => ⟨List.replicate 64 0, fun _ => true, 0, false⟩
  let base := strict config
  let outcome := match withPadding config padding with
    | .error code => s!"{code}"
    | .ok next => s!"0 {next.pad} {next.strictMode}"
  return s!"{base.pad} {base.strictMode} {outcome}"
