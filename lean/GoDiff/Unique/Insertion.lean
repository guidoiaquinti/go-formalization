import GoDiff.Math.Bits.Tuple
import GoLean.Unique.Insertion

open GoLean.Unique

private def render : InsertTree → Nat → String
  | _, 0 => "depth"
  | .leaf chain, _ => "L" ++ String.intercalate "," (chain.map fun e => toString e.identity)
  | .branch children, fuel+1 =>
    let children := (List.range 16).filterMap fun i =>
      (children.find? (fun (j,_) => i == j)).map fun (_,child) => s!"{i}:{render child fuel}"
    "B(" ++ String.intercalate ";" children ++ ")"

def main : IO Unit := runTuple fun row => do
  let [x,y,z,oldHash,newHash,thirdHash,dead] := row
    | throw (IO.userError "expected unique insertion inputs")
  let a : StoredKey := ⟨1,some x,oldHash.toNat⟩
  let b : StoredKey := ⟨2,some y,newHash.toNat⟩
  let expanded := (canonExpand [a] b 16).map (fun t => render t 18)
  let root : InsertTree := if dead == 0 then .branch [] else .branch
    [((oldHash.toNat >>> 60)%16,.leaf [⟨0,none,oldHash.toNat⟩])]
  let result := do
    let (a,t) ← loadOrStore root x oldHash.toNat 1 16
    let (b,t) ← loadOrStore t y newHash.toNat 2 16
    let (c,t) ← loadOrStore t z thirdHash.toNat 3 16
    return s!"{a},{b},{c}|{render t 18}"
  return s!"{expanded.getD "panic"}|{result.getD "panic"}"
