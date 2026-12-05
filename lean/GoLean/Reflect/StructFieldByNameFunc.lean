import GoLean.Reflect.TypeFieldByName

namespace GoLean.Reflect.StructFieldByNameFunc

open GoLean.Reflect.VisibleFields (Field Candidate)
open GoLean.Reflect.TypeFieldByName
  (Visit atVisit declaredCandidates nextFrontier declaredNext selectLevel next_frontier_declared_edges)

def declaredHits (nodes : Array (List Field)) (predicate : Nat → Bool)
    (frontier : List Visit) : List Candidate :=
  frontier.flatMap fun visit =>
    (declaredCandidates nodes visit).filter fun candidate => predicate candidate.field.name

private theorem matching_candidates (nodes : Array (List Field)) (predicate : Nat → Bool)
    (frontier : List Visit) :
    (frontier.flatMap fun visit =>
      (atVisit nodes visit).filter fun candidate => predicate candidate.field.name) =
      declaredHits nodes predicate frontier := by
  simp [declaredHits, atVisit, declaredCandidates, List.zipIdx_eq_zip_range']

private def search (nodes : Array (List Field)) (predicate : Nat → Bool) :
    Nat → List Visit → Option Candidate
  | 0, _ => none
  | fuel + 1, frontier =>
    let hits := frontier.flatMap fun visit =>
      (atVisit nodes visit).filter fun candidate => predicate candidate.field.name
    selectLevel hits fun _ =>
      let next := nextFrontier nodes frontier
      if next.isEmpty then none else search nodes predicate fuel next

/-- Go 1.27.0, src/reflect/type.go:1239–1341. The predicate is pure
on field-name identities. Enumerating acyclic paths preserves the
multiplicity of potential matches at a level. -/
def structFieldByNameFunc (nodes : Array (List Field)) (predicate : Nat → Bool) : Option Candidate :=
  search nodes predicate nodes.size [⟨0, [], []⟩]

inductive MissPath (nodes : Array (List Field)) (predicate : Nat → Bool) :
    Nat → List Visit → List Visit → Prop where
  | here (frontier : List Visit) : MissPath nodes predicate 0 frontier frontier
  | step {distance : Nat} {frontier terminal : List Visit}
      (miss : declaredHits nodes predicate frontier = [])
      (continues : (declaredNext nodes frontier).isEmpty = false)
      (rest : MissPath nodes predicate distance (declaredNext nodes frontier) terminal) :
      MissPath nodes predicate (distance + 1) frontier terminal

inductive Terminal (nodes : Array (List Field)) (predicate : Nat → Bool) (frontier : List Visit) :
    Option Candidate → Prop where
  | unique {found : Candidate} (hits : declaredHits nodes predicate frontier = [found]) :
      Terminal nodes predicate frontier (some found)
  | ambiguous {a b : Candidate} {others : List Candidate}
      (hits : declaredHits nodes predicate frontier = a :: b :: others) :
      Terminal nodes predicate frontier none
  | exhausted (hits : declaredHits nodes predicate frontier = [])
      (last : (declaredNext nodes frontier).isEmpty = true) :
      Terminal nodes predicate frontier none

private theorem search_first_terminal (nodes : Array (List Field)) (predicate : Nat → Bool)
    (distance : Nat) (frontier terminal : List Visit) (result : Option Candidate)
    (misses : MissPath nodes predicate distance frontier terminal)
    (stop : Terminal nodes predicate terminal result) (extra : Nat) :
    search nodes predicate (distance + (extra + 1)) frontier = result := by
  induction misses with
  | here =>
    cases stop with
    | unique hits => simp [search, matching_candidates, selectLevel, hits]
    | ambiguous hits => simp [search, matching_candidates, selectLevel, hits]
    | exhausted hits last => simp [search, matching_candidates, selectLevel, hits, next_frontier_declared_edges, last]
  | step miss continues _ ih =>
    simpa [Nat.succ_add, search, matching_candidates, selectLevel, next_frontier_declared_edges, miss, continues] using ih stop

theorem structFieldByNameFunc_first_terminating_frontier
    (nodes : Array (List Field)) (predicate : Nat → Bool) (distance extra : Nat)
    (terminal : List Visit) (result : Option Candidate)
    (size : nodes.size = distance + (extra + 1))
    (misses : MissPath nodes predicate distance [⟨0, [], []⟩] terminal)
    (stop : Terminal nodes predicate terminal result) :
    structFieldByNameFunc nodes predicate = result := by
  rw [structFieldByNameFunc, size]
  exact search_first_terminal nodes predicate distance _ terminal result misses stop extra

end GoLean.Reflect.StructFieldByNameFunc
