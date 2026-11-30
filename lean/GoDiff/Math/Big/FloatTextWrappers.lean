import GoLean.Math.Big.FloatTextWrappers
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatTextWrappers
open GoLean.Math.Big.FloatState (State Magnitude)

def main : IO Unit := runTuple fun row => do
  let kind :: negative :: value :: scale :: precision :: initial := row
    | throw (IO.userError "expected floating state and byte initial")
  let magnitude : Magnitude := if kind == 2 then .infinity else if kind == 1 then
     .finite value.toNat scale else .zero
  let x : Option State := if kind == 3 then none else some ⟨magnitude,negative != 0,precision.toNat,0,0⟩
  let wire := fun (v : List Nat) => String.intercalate "," (v.map toString)
  let s := match floatString x with | none => "panic" | some text => wire text
  return s!"{wire (appendText (initial.map Int.toNat) x)}|{wire (marshalText x)}|{s}"
