import GoDiff.Math.Bits.Tuple
import GoLean.Unique.CollisionChain

open GoLean.Unique

private def trie (chain : List ChainEntry) (hash depth : Nat) (present : Bool) : CanonNode :=
  match depth with
  | 0 => .indirect (if present then [(hash%16,.entry chain)] else [])
  | d+1 => .indirect [((hash >>> (4*(d+1)))%16,trie chain hash d present)]

def main : IO Unit := runTuple fun row => do
  let [n,live,pattern,key,weak,hash,depth,present] := row.map Int.toNat
    | throw (IO.userError "expected unique collision chain")
  let chain := (List.range n).map fun i =>
    if live.testBit i then ChainEntry.mk (i+1) (some (Int.ofNat ((pattern+5*i)%7))) (i+1)
    else ChainEntry.mk (i+1) none 0
  let lookup := entryLookup chain key
  let weak := if weak > 0 && weak ≤ n && !live.testBit (weak-1) then 0 else weak
  let shift := 4*(15-depth)
  let root := trie chain (hash >>> shift) depth (present != 0 && n != 0)
  let loaded := (canonLoad root hash key 16).bind id
  let pruned := (entryPrune chain).map (fun e => toString e.identity)
  return s!"{(lookup.map ChainEntry.identity).getD 0}|{hasWeakPointer chain weak}|{(loaded.map ChainEntry.identity).getD 0}|{String.intercalate "," pruned}|{canonLoad newCanonMap hash key 16 |>.isSome}"
