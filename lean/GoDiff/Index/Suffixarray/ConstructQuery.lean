import GoLean.Index.Suffixarray.ConstructQuery
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def render (r : Option (List (Nat × Nat))) : String :=
  match r with
  | none => "nil"
  | some pairs => String.intercalate "," (pairs.map fun (a,b) => s!"{a}:{b}")

def main : IO Unit := runTuple fun row => do
  let width :: threshold :: nilData :: limit :: raw := row |
    throw (IO.userError "expected suffix bytes and query options")
  let raw := raw.map (BitVec.ofInt 8)
  let idx := newIndex ⟨if nilData != 0 then none else some raw,raw.length⟩ threshold
  let repr := if idx.sa.words32.backing.isSome then 32 else 64
  let texts := [text32 raw |>.map BitVec.toNat,text64 raw |>.map BitVec.toNat]
  let nativeOrder := if repr == 32 then (idx.sa.words32.backing.getD []).map BitVec.toNat
    else (idx.sa.words64.backing.getD []).map BitVec.toNat
  let arrays := (nativeOrder :: texts).map fun a => String.intercalate "," (a.map toString)
  let patterns : List QueryPattern := [.runs,.literal [97],.literal [97,97],.literal [97,98],.aRun]
  return String.intercalate "|" ([toString repr] ++ arrays ++
    patterns.map (fun p => render (indexFindAllIndex width.toNat idx p limit)))
