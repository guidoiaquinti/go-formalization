import GoLean.Reflect.VisibleFields

namespace GoLean.Reflect.TypeFieldByName

open VisibleFields (Field Candidate)

structure Visit where
  identity : Nat
  ancestors : List Nat
  path : List Nat

def nameMatches (query : Nat) (candidate : Candidate) : Bool :=
  candidate.field.name == query

def atVisit (nodes : Array (List Field)) (visit : Visit) : List Candidate :=
  if visit.ancestors.contains visit.identity then [] else
    (nodes[visit.identity]?.getD []).zipIdx.map fun (field, index) =>
      ⟨field, visit.path ++ [index]⟩

def expand (visit : Visit) (candidates : List Candidate) : List Visit :=
  candidates.filterMap fun candidate =>
    candidate.field.embeddedStruct.map fun child =>
      ⟨child, visit.identity :: visit.ancestors, candidate.path⟩

def selectLevel (hits : List Candidate) (lower : Unit → Option Candidate) : Option Candidate :=
  match hits with
  | [] => lower ()
  | [candidate] => some candidate
  | _ :: _ :: _ => none

def frontierHits (nodes : Array (List Field)) (query : Nat)
    (frontier : List Visit) : List Candidate :=
  frontier.flatMap fun visit => (atVisit nodes visit).filter (nameMatches query)

/-- Read the declarations in their stored order and attach each full path.
Membership in the ancestor list suppresses cyclic visits. -/
def declaredCandidates (nodes : Array (List Field)) (visit : Visit) : List Candidate :=
  if visit.identity ∈ visit.ancestors then [] else
    let fields := nodes[visit.identity]?.getD []
    (fields.zip (List.range' 0 fields.length)).map fun (field, index) =>
      ⟨field, visit.path ++ [index]⟩

/-- A query matches precisely declarations with the same name identity.
The harness assigns the same identity only to byte-equal names. -/
def declaredMatches (nodes : Array (List Field)) (query : Nat)
    (visit : Visit) : List Candidate :=
  (declaredCandidates nodes visit).filter fun candidate => decide (candidate.field.name = query)

def declaredFrontierHits (nodes : Array (List Field)) (query : Nat)
    (frontier : List Visit) : List Candidate :=
  frontier.flatMap (declaredMatches nodes query)

private theorem atVisit_declared_candidates (nodes : Array (List Field)) (visit : Visit) :
    atVisit nodes visit = declaredCandidates nodes visit := by
  simp [atVisit, declaredCandidates, List.zipIdx_eq_zip_range']

private theorem nameMatches_exact (query : Nat) :
    nameMatches query = fun candidate => decide (candidate.field.name = query) := by
  funext candidate
  apply Bool.eq_iff_iff.mpr
  simp [nameMatches, beq_iff_eq]

private theorem visit_matches_exact (nodes : Array (List Field)) (query : Nat) (visit : Visit) :
    (atVisit nodes visit).filter (nameMatches query) = declaredMatches nodes query visit := by
  rw [atVisit_declared_candidates, nameMatches_exact]
  rfl

private theorem frontier_hits_exact (nodes : Array (List Field)) (query : Nat)
    (frontier : List Visit) : frontierHits nodes query frontier = declaredFrontierHits nodes query frontier := by
  simp [frontierHits, declaredFrontierHits, visit_matches_exact]

private theorem root_hit_exact (nodes : Array (List Field)) (query : Nat) :
    (atVisit nodes ⟨0, [], []⟩).find? (nameMatches query) =
      (declaredMatches nodes query ⟨0, [], []⟩).head? := by
  rw [← List.head?_filter, visit_matches_exact]

def nextFrontier (nodes : Array (List Field)) (frontier : List Visit) : List Visit :=
  frontier.flatMap fun visit => expand visit (atVisit nodes visit)

/-- Each anonymous struct edge contributes one visit with its declaration
index, in field order. Separate paths to the same type remain separate. -/
def declaredChildren (nodes : Array (List Field)) (parent : Visit) : List Visit :=
  if parent.identity ∈ parent.ancestors then [] else
    ((nodes[parent.identity]?.getD []).zipIdx).filterMap fun (field, index) =>
      match field.embeddedStruct with
      | none => none
      | some child =>
        some ⟨child, parent.identity :: parent.ancestors, parent.path ++ [index]⟩

def declaredNext (nodes : Array (List Field)) (frontier : List Visit) : List Visit :=
  frontier.flatMap (declaredChildren nodes)

theorem expand_declared_children (nodes : Array (List Field)) (parent : Visit) :
    expand parent (atVisit nodes parent) = declaredChildren nodes parent := by
  by_cases cycle : parent.identity ∈ parent.ancestors
  · simp [expand, atVisit, declaredChildren, cycle]
  · simp only [atVisit, declaredChildren, List.contains_iff_mem, cycle, ite_false, expand,
      List.filterMap_map]
    congr 1
    funext item
    rcases item with ⟨field, index⟩
    cases h : field.embeddedStruct <;> simp [h]

theorem next_frontier_declared_edges (nodes : Array (List Field)) (frontier : List Visit) :
    nextFrontier nodes frontier = declaredNext nodes frontier := by
  simp [nextFrontier, declaredNext, expand_declared_children]

def search : Nat → Array (List Field) → Nat → List Visit → Option Candidate
  | 0, _, _, _ => none
  | fuel + 1, nodes, query, frontier =>
    selectLevel (frontierHits nodes query frontier) fun _ =>
      let next := nextFrontier nodes frontier
      if next.isEmpty then none else search fuel nodes query next

/-- Go 1.27.0, src/reflect/type.go:788–794 and 1237–1355.
Run the top-level first-match fast path (including duplicate blank names),
then search successive embedded depth levels. Enumerating acyclic paths
retains multiplicity without the pinned source's capped counts per type. -/
def fieldByName (nodes : Array (List Field)) (rejected : Option String)
    (query : Nat) : Except String (Option Candidate) :=
  match rejected with
  | some name => .error ("reflect: FieldByName of non-struct type " ++ name)
  | none =>
    if query == 0 then .ok none else
      let root : Visit := ⟨0, [], []⟩
      let fields := atVisit nodes root
      match fields.find? (nameMatches query) with
      | some found => .ok (some found)
      | none => .ok (search nodes.size nodes query (expand root fields))

theorem empty_name (nodes : Array (List Field)) :
    fieldByName nodes none 0 = .ok none := rfl

theorem receiver_precedence (nodes : Array (List Field)) (name : String) (query : Nat) :
    fieldByName nodes (some name) query =
      .error ("reflect: FieldByName of non-struct type " ++ name) := rfl

theorem direct_first (nodes : Array (List Field)) (query : Nat) (found : Candidate)
    (nonempty : query ≠ 0) (first : (declaredMatches nodes query ⟨0, [], []⟩).head? = some found) :
    fieldByName nodes none query = .ok (some found) := by
  simp [fieldByName, root_hit_exact, nonempty, first]

/-- Each skipped level has no matching field and a nonempty successor.
The distance measures transitions before the first terminating frontier. -/
inductive MissPath (nodes : Array (List Field)) (query : Nat) :
    Nat → List Visit → List Visit → Prop where
  | here (frontier : List Visit) : MissPath nodes query 0 frontier frontier
  | step {distance : Nat} {frontier terminal : List Visit}
      (miss : declaredFrontierHits nodes query frontier = [])
      (continues : (declaredNext nodes frontier).isEmpty = false)
      (rest : MissPath nodes query distance (declaredNext nodes frontier) terminal) :
      MissPath nodes query (distance + 1) frontier terminal

/-- A unique hit returns its candidate. Multiple hits or exhaustion
produce a miss, irrespective of how much search fuel remains. -/
inductive Terminal (nodes : Array (List Field)) (query : Nat) (frontier : List Visit) :
    Option Candidate → Prop where
  | unique {found : Candidate} (hits : declaredFrontierHits nodes query frontier = [found]) :
      Terminal nodes query frontier (some found)
  | ambiguous {a b : Candidate} {others : List Candidate}
      (hits : declaredFrontierHits nodes query frontier = a :: b :: others) :
      Terminal nodes query frontier none
  | exhausted (hits : declaredFrontierHits nodes query frontier = [])
      (last : (declaredNext nodes frontier).isEmpty = true) :
      Terminal nodes query frontier none

theorem search_first_terminal (nodes : Array (List Field)) (query distance : Nat)
    (frontier terminal : List Visit) (result : Option Candidate)
    (misses : MissPath nodes query distance frontier terminal)
    (stop : Terminal nodes query terminal result) (extra : Nat) :
    search (distance + (extra + 1)) nodes query frontier = result := by
  induction misses with
  | here =>
    cases stop with
    | unique hits => simp [search, frontier_hits_exact, selectLevel, hits]
    | ambiguous hits => simp [search, frontier_hits_exact, selectLevel, hits]
    | exhausted hits last => simp [search, frontier_hits_exact, selectLevel, hits, next_frontier_declared_edges, last]
  | step miss continues _ ih =>
    simpa [Nat.succ_add, search, frontier_hits_exact, selectLevel, next_frontier_declared_edges, miss, continues] using ih stop

theorem first_terminating_frontier (nodes : Array (List Field)) (query distance extra : Nat)
    (terminal : List Visit) (result : Option Candidate) (nonempty : query ≠ 0)
    (size : nodes.size = distance + (extra + 1))
    (rootMiss : (declaredMatches nodes query ⟨0, [], []⟩).head? = none)
    (misses : MissPath nodes query distance (declaredChildren nodes ⟨0, [], []⟩) terminal)
    (stop : Terminal nodes query terminal result) :
    fieldByName nodes none query = .ok result := by
  simp only [fieldByName, root_hit_exact, nonempty, beq_iff_eq, ite_false, rootMiss, size, expand_declared_children]
  rw [search_first_terminal nodes query distance _ terminal result misses stop extra]

theorem promoted_unique (nodes : Array (List Field)) (query fuel : Nat)
    (frontier : List Visit) (found : Candidate)
    (hits : declaredFrontierHits nodes query frontier = [found]) :
    search (fuel + 1) nodes query frontier = some found := by
  simp [search, frontier_hits_exact, hits, selectLevel]

theorem ambiguity_stops (nodes : Array (List Field)) (query fuel : Nat)
    (frontier : List Visit) (a b : Candidate) (rest : List Candidate)
    (hits : declaredFrontierHits nodes query frontier = a :: b :: rest) :
    search (fuel + 1) nodes query frontier = none := by
  simp [search, frontier_hits_exact, hits, selectLevel]

theorem first_embedded_unique (nodes : Array (List Field)) (query fuel : Nat)
    (found : Candidate) (nonempty : query ≠ 0)
    (size : nodes.size = fuel + 1)
    (rootMiss : (declaredMatches nodes query ⟨0, [], []⟩).head? = none)
    (hits : declaredFrontierHits nodes query (expand ⟨0, [], []⟩ (atVisit nodes ⟨0, [], []⟩)) = [found]) :
    fieldByName nodes none query = .ok (some found) := by
  simp [fieldByName, root_hit_exact, nonempty, rootMiss, size, promoted_unique nodes query fuel _ found hits]

theorem first_embedded_ambiguity (nodes : Array (List Field)) (query fuel : Nat)
    (a b : Candidate) (others : List Candidate) (nonempty : query ≠ 0)
    (size : nodes.size = fuel + 1)
    (rootMiss : (declaredMatches nodes query ⟨0, [], []⟩).head? = none)
    (hits : declaredFrontierHits nodes query (expand ⟨0, [], []⟩ (atVisit nodes ⟨0, [], []⟩)) = a :: b :: others) :
    fieldByName nodes none query = .ok none := by
  simp [fieldByName, root_hit_exact, nonempty, rootMiss, size, ambiguity_stops nodes query fuel _ a b others hits]

private def field (name : Nat) (child : Option Nat := none) : Field :=
  ⟨name, 1, 0, 0, 0, child.isSome, child⟩

theorem shared_type_annihilation :
    fieldByName #[[field 1 (some 1), field 2 (some 1)], [field 3]] none 3 = .ok none := by rfl

theorem unique_promoted_index :
    fieldByName #[[field 1 (some 1)], [field 2, field 3]] none 3 =
      .ok (some ⟨field 3, [0,1]⟩) := by rfl

end GoLean.Reflect.TypeFieldByName
