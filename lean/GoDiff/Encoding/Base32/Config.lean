import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base32.Config

open GoLean.Encoding.Base32

private def standard : List Nat :=
  "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".toList.map Char.toNat

def main : IO Unit := runTuple fun row => do
  let [variant, padding] := row | throw (IO.userError "expected variant and padding")
  let config : Config := match variant with
    | 0 => ⟨standard, standard.contains, 61⟩
    | 1 =>
      let symbols := (List.range 32).map (· + 192)
      ⟨symbols, symbols.contains, -1⟩
    | _ => ⟨List.replicate 32 0, fun _ => true, 0⟩
  match withPadding config padding with
  | .error code => return toString code
  | .ok next => return s!"0 {next.pad}"
