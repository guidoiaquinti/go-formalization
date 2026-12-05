import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Implements

open GoLean.Go.Types.Implements
open GoLean.Go.Types.TermAlgebra

private def term (id : Nat) (tilde : Bool) : GoLean.Go.Types.TermAlgebra.Set :=
  some ⟨tilde, some ⟨id, id, ""⟩⟩

private def iView (tag : Int) : InterfaceView :=
  match tag with
  | 1 => ⟨[1], none, false⟩
  | 2 => ⟨[], some [term 1 false], true⟩
  | 3 => ⟨[], some [term 1 true], true⟩
  | 4 => ⟨[], some [term 1 true, term 2 true], true⟩
  | 5 => ⟨[], some [], false⟩
  | 6 => ⟨[], none, true⟩
  | 7 => ⟨[1], some [term 1 true], true⟩
  | 8 => ⟨[], some [term 3 true], false⟩
  | _ => ⟨[], none, false⟩

def main : IO Unit := runTuple fun row => do
  let [valid, invalidBase, id, underlying, method, iface, comparable, specComparable, dst] := row
    | throw (IO.userError "expected source observations and destination tag")
  let methods := if method = 0 then [] else [method.toNat]
  let src : Source := ⟨valid == 1, invalidBase == 1, ⟨id.toNat, underlying.toNat, ""⟩,
    methods, if iface < 0 then none else some (iView iface), comparable == 1⟩
  let target := iView dst
  return s!"{implements src target} {satisfies src target (specComparable == 1)}"
