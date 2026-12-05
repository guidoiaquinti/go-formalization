import GoDiff.Math.Bits.Tuple
import GoLean.Unique.Cleanup

open GoLean.Unique

private def makeTree (hash : Nat) (chain : List ChainEntry) (keep here : Nat) :
    Nat → CanonNode
  | 0 => .indirect []
  | depth+1 =>
    let slot := (hash >>> (60-4*here)) % 16
    let siblings := if here == keep then [((slot+1)%16,.entry [⟨100,some 0,100⟩])] else []
    let path := if depth == 0 then
                  if chain.isEmpty then [] else [(slot,.entry chain)]
                else [(slot,makeTree hash chain keep (here+1) depth)]
    .indirect (path ++ siblings)

private def render : CanonNode → Nat → String
  | _, 0 => "depth"
  | .entry chain, _ => "L" ++ String.intercalate "," (chain.map fun e => toString e.identity)
  | .indirect children, fuel+1 =>
    let parts := (List.range 16).filterMap fun i =>
      (children.find? (fun (j,_) => i == j)).map fun (_,child) => s!"{i}:{render child fuel}"
    "B(" ++ String.intercalate ";" parts ++ ")"

def main : IO Unit := runTuple fun row => do
  let [n,live,hash,depth,keep,probe] := row.map Int.toNat
    | throw (IO.userError "expected unique cleanup inputs")
  let chain := (List.range n).map fun i =>
    if live.testBit i then ChainEntry.mk (i+1) (some i) (i+1)
    else ChainEntry.mk (i+1) none 0
  let root := makeTree hash chain keep 0 (depth+1)
  let result := canonCleanup root hash (if probe == 0 then 0 else 99)
  return match result with
  | none => "panic"
  | some (tree,dead) => s!"{dead}|{render tree 18}"
