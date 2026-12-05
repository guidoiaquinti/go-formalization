import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.DeepEqual

open GoLean.Reflect.DeepEqual

private def pairs : List Int → List (Nat × Nat)
  | a :: b :: rest => (a.toNat, b.toNat) :: pairs rest
  | _ => []

private def decode : Nat → List Int → List Node
  | fuel+1, typ :: kind :: identity :: scalar :: count :: mapLen :: data =>
    let children := (data.take count.toNat).map Int.toNat
    let entries := pairs ((data.drop count.toNat).take (2*mapLen.toNat))
    ⟨typ.toNat, kind.toNat, identity.toNat, scalar.toNat, children, entries⟩ ::
      decode fuel (data.drop (count.toNat+2*mapLen.toNat))
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let left :: right :: rest := row | throw (IO.userError "expected equality graph")
  let graph := (decode rest.length rest).toArray
  return s!"{if deepEqual graph left.toNat right.toNat then 1 else 0} {if deepValueEqual graph left.toNat right.toNat then 1 else 0}"
