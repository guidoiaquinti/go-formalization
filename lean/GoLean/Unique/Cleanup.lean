import GoLean.Unique.CollisionChain

namespace GoLean.Unique

private def cleanupAt (root : CanonNode) (hash weak : Nat) :
    Nat → Option (CanonNode × Bool × Nat)
  | 0 => none
  | level+1 => do
    let .indirect children := root | none
    let slot := (hash >>> (4*level)) % 16
    let found := children.find? (fun (i,_) => i == slot)
    let rest := children.filter (fun (i,_) => i != slot)
    match found with
    | none => return (root,false,0)
    | some (_, .entry chain) =>
      if !hasWeakPointer chain weak then return (root,false,0)
      let kept := entryPrune chain
      return (.indirect (if kept.isEmpty then rest else (slot,.entry kept)::rest),true,0)
    | some (_, .indirect inner) =>
      let (next,changed,dead) ← cleanupAt (.indirect inner) hash weak level
      if !changed then return (root,false,dead)
      match next with
      | .indirect [] => return (.indirect rest,true,dead+1)
      | _ => return (.indirect ((slot,next)::rest),true,dead)

/-- Go 1.27.0 unique/canonmap.go:180–251, for a sequential snapshot.
Returns the surviving trie and number of disconnected indirect nodes. -/
def canonCleanup (root : CanonNode) (hash weak : Nat) : Option (CanonNode × Nat) :=
  (cleanupAt root hash weak 16).map (fun (root,_,dead) => (root,dead))

theorem canonCleanup_empty (hash weak : Nat) :
    canonCleanup (.indirect []) hash weak = some (.indirect [],0) := rfl

end GoLean.Unique
