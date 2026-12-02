import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.NistECDH

open GoLean.Crypto.Ecdh

def key (profile : Int) : Option (Nat × Nat) :=
  if profile == 0 then none else some (0, (profile - 1).toNat)

def main : IO Unit := runTuple fun row => do
  let [receiver, l, r, mode] := row | throw (IO.userError "expected four profiles")
  let exchange := fun (a b : Nat) => s!"delegate {a} {b} {mode}"
  let native := if receiver == 0 then none else
    some (if receiver == 1 then none else some exchange)
  match nistECDH false exchange native (key l) (key r) with
  | .runtimePanic => return "panic"
  | .delegated outcome => return outcome
