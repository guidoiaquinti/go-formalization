import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JoinMarshalers

open GoLean.Encoding.Json

def runTypedArshalers : IO Unit := runTuple fun row => do
  let source (index : Nat) (code : Int) : Option (MarshalerList Nat) :=
    match code with
    | 0 => none
    | 1 => some ⟨[], false⟩
    | 2 => some ⟨[], true⟩
    | 3 => some ⟨[2 * index], false⟩
    | 4 => some ⟨[2 * index], true⟩
    | _ => some ⟨[2 * index, 2 * index + 1], false⟩
  let joined := joinMarshalers (row.zipIdx.map fun (code, index) => source index code)
  return match joined with
    | none => "nil"
    | some result =>
      s!"{result.fromAny}|{String.intercalate "," (result.callbacks.map toString)}"
