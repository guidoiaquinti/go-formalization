import GoLean.Go.Types.ScopeMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ScopeMetadata

private def name (n : Int) : String :=
  match n with | 0 => "a" | 1 => "A" | 2 => "alpha" | _ => "_"

private def wire (xs : List Nat) : String :=
  String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let [parent,count,grand,quota,query,idx,a,b,c,key,old] := row
    | throw (IO.userError "expected scope fixture")
  let parent := parent.toNat
  let root := newScope [] parent 2 (if parent == 1 then 0 else 10) (if parent == 1 then 0 else 57)
  let scopes := (List.range count.toNat).foldl
    (fun xs i => newScope xs 2 (3+i) (11+15*i) (24+15*i)) root
  let scopes := if grand != 0 then newScope scopes 3 6 14 17 else scopes
  let some root := scopes.find? (fun s => s.identity == 2) | throw (IO.userError "missing root")
  let objects : List Binding := [⟨name a,1,0⟩,⟨name b,2,if old == 0 then 0 else 7⟩,⟨name c,3,0⟩]
  let (root, receipts) := objects.foldl (fun (s,out) o =>
    let (next,duplicate,parent) := scopeInsert s o
    (next,out ++ [(duplicate.map (·.identity)).getD 0,parent])) (root,[])
  let metadata := scopes.flatMap fun s =>
    [scopeParent s,s.number,scopePos s,scopeEnd s]
  let names := String.intercalate "," (scopeNames root)
  let top := scopeInnermost scopes query.toNat scopes.length 2
  let found := (scopeLookup root (name key)).map (·.identity)
  return s!"{wire metadata}|{scopeNumChildren root}:{(scopeChild root idx.toNat).getD 0}:{wire (scopeChildren root quota.toNat)}|{scopeContains root query.toNat}:{top.getD 0}|{scopeLen root}:{names}:{found.getD 0}:{wire receipts}"
