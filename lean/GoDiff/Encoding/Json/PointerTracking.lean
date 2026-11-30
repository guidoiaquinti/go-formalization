import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PointerTracking

open GoLean.Encoding.Json.PointerTracking

private def catalog : Array Key := #[
  ⟨0,1,0⟩,⟨0,1,0⟩,⟨0,2,0⟩,⟨1,1,0⟩,⟨0,0,0⟩,⟨1,0,0⟩,
  ⟨2,3,2⟩,⟨2,3,2⟩,⟨2,3,3⟩,⟨2,4,2⟩,⟨3,3,2⟩,⟨2,0,0⟩,
  ⟨4,5,0⟩,⟨4,6,0⟩]

private def render (seen : Seen) : String :=
  s!"{seen.isNone}:{(seen.getD []).length}"

def main : IO Unit := runTuple fun row => do
  let [mode, a, b, c] := row | throw (IO.userError "expected pointer tracking fixture")
  let a := catalog[a.toNat]!
  let b := catalog[b.toNat]!
  let c := catalog[c.toNat]!
  let seen : Seen := if mode % 2 == 0 then none else some []
  let initial := if mode / 2 == 0 then seen else leavePointer seen c
  let (error1, one) := visitPointer initial a
  let (error2, two) := visitPointer one b
  let three := leavePointer two c
  let (error4, four) := visitPointer three a
  let five := leavePointer four a
  let (error6, six) := visitPointer five b
  return String.intercalate "|" [
    render initial, s!"{error1}:{render one}", s!"{error2}:{render two}", render three,
    s!"{error4}:{render four}", render five, s!"{error6}:{render six}"]
