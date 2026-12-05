namespace GoLean.Encoding.Gob

structure ArrayDescriptor where
  typeId : Nat
  name : String
  length : Nat

private def arrayHeading (a : ArrayDescriptor) : String :=
  "[" ++ toString a.length ++ "]"

/-- Each list entry describes the next array on the resolved element chain.
A repeated ID retains its name and stops recursion. A nonarray leaf supplies
its already-resolved display text. -/
private def arraySafeDisplay (leaf : String) (seen : List Nat) :
    List ArrayDescriptor → String
  | [] => leaf
  | a :: tail =>
    if a.typeId ∈ seen then a.name
    else arrayHeading a ++ arraySafeDisplay leaf (a.typeId :: seen) tail

/-- Go 1.27.0 encoding/gob/type.go:321–329. The wrapper starts with a fresh
seen map, so its root always contributes an array heading. -/
def arrayTypeString (a : ArrayDescriptor) (tail : List ArrayDescriptor) (leaf : String) : String :=
  arraySafeDisplay leaf [] (a :: tail)

private theorem arraySafeDisplay_distinct (leaf : String) (seen : List Nat)
    (chain : List ArrayDescriptor) (fresh : ∀ a ∈ chain, a.typeId ∉ seen)
    (unique : (chain.map ArrayDescriptor.typeId).Nodup) :
    arraySafeDisplay leaf seen chain = (chain.map arrayHeading).foldr (· ++ ·) "" ++ leaf := by
  induction chain generalizing seen with
  | nil => simp [arraySafeDisplay]
  | cons a tail ih =>
    have rootFresh := fresh a (List.mem_cons_self ..)
    have ⟨rootUnique, tailUnique⟩ := List.nodup_cons.mp unique
    have tailFresh (b : ArrayDescriptor) (member : b ∈ tail) : b.typeId ∉ a.typeId :: seen := by
      intro clash
      rcases List.mem_cons.mp clash with same | prior
      · exact rootUnique (List.mem_map.mpr ⟨b, member, same⟩)
      · exact fresh b (List.mem_cons_of_mem _ member) prior
    simp [arraySafeDisplay, rootFresh, ih _ tailFresh tailUnique, String.append_assoc]

theorem arrayTypeString_acyclic (a : ArrayDescriptor) (tail : List ArrayDescriptor) (leaf : String)
    (unique : ((a :: tail).map ArrayDescriptor.typeId).Nodup) :
    arrayTypeString a tail leaf =
      ((a :: tail).map (fun d => "[" ++ toString d.length ++ "]")).foldr (· ++ ·) "" ++ leaf := by
  have headings : arrayHeading = (fun d => "[" ++ toString d.length ++ "]") := rfl
  rw [← headings]
  exact arraySafeDisplay_distinct leaf [] (a :: tail) (by simp) unique

theorem arrayTypeString_repeat (a repeated : ArrayDescriptor) (tail : List ArrayDescriptor)
    (leaf : String) (same : repeated.typeId = a.typeId) :
    arrayTypeString a (repeated :: tail) leaf = ("[" ++ toString a.length ++ "]") ++ repeated.name := by
  simp [arrayTypeString, arraySafeDisplay, arrayHeading, same]

theorem arrayTypeString_nestedRepeat (outer a repeated : ArrayDescriptor)
    (tail : List ArrayDescriptor) (leaf : String) (distinct : a.typeId ≠ outer.typeId)
    (same : repeated.typeId = a.typeId) :
    arrayTypeString outer (a :: repeated :: tail) leaf =
      ("[" ++ toString outer.length ++ "]") ++ (("[" ++ toString a.length ++ "]") ++ repeated.name) := by
  simp [arrayTypeString, arraySafeDisplay, arrayHeading, distinct, same]


private theorem arraySafeDisplay_revisit (leaf : String) (seen : List Nat)
    (chain : List ArrayDescriptor) (repeated : ArrayDescriptor) (tail : List ArrayDescriptor)
    (fresh : ∀ a ∈ chain, a.typeId ∉ seen)
    (unique : (chain.map ArrayDescriptor.typeId).Nodup)
    (visited : repeated.typeId ∈ seen ∨ repeated.typeId ∈ chain.map ArrayDescriptor.typeId) :
    arraySafeDisplay leaf seen (chain ++ repeated :: tail) =
      (chain.map arrayHeading).foldr (· ++ ·) "" ++ repeated.name := by
  induction chain generalizing seen with
  | nil =>
    have found : repeated.typeId ∈ seen := by simpa using visited
    simp [arraySafeDisplay, found]
  | cons a rest ih =>
    have rootFresh := fresh a (List.mem_cons_self ..)
    have ⟨rootUnique, restUnique⟩ := List.nodup_cons.mp unique
    have restFresh (b : ArrayDescriptor) (member : b ∈ rest) : b.typeId ∉ a.typeId :: seen := by
      intro clash
      rcases List.mem_cons.mp clash with same | prior
      · exact rootUnique (List.mem_map.mpr ⟨b, member, same⟩)
      · exact fresh b (List.mem_cons_of_mem _ member) prior
    have nowVisited :
        repeated.typeId ∈ a.typeId :: seen ∨ repeated.typeId ∈ rest.map ArrayDescriptor.typeId := by
      simpa only [List.map_cons, List.mem_cons, or_assoc, or_left_comm] using visited
    simp [arraySafeDisplay, rootFresh, ih _ restFresh restUnique nowVisited, String.append_assoc]

/-- At the first repeated ID, stop after the entire distinct prefix and use
the revisited descriptor name, regardless of which prefix entry is revisited. -/
theorem arrayTypeString_revisit (a repeated : ArrayDescriptor) (chain tail : List ArrayDescriptor)
    (leaf : String) (unique : ((a :: chain).map ArrayDescriptor.typeId).Nodup)
    (visited : repeated.typeId ∈ (a :: chain).map ArrayDescriptor.typeId) :
    arrayTypeString a (chain ++ repeated :: tail) leaf =
      ((a :: chain).map (fun d => "[" ++ toString d.length ++ "]")).foldr (· ++ ·) "" ++
        repeated.name :=
  arraySafeDisplay_revisit leaf [] (a :: chain) repeated tail (by simp) unique (.inr visited)

/-- A missing key differs from a stored false value, even though neither
causes cycle detection. An absent outer option represents a nil Go map. -/
abbrev ArraySeen := Nat → Option Bool

private def markArray (seen : ArraySeen) (id : Nat) : ArraySeen :=
  fun key => if key = id then some true else seen key

private def arrayWalk (leaf : String) (seen : ArraySeen) :
    List ArrayDescriptor → String × ArraySeen
  | [] => (leaf, seen)
  | a :: tail =>
    if seen a.typeId = some true then (a.name, seen)
    else
      let (text, after) := arrayWalk leaf (markArray seen a.typeId) tail
      (arrayHeading a ++ text, after)

/-- Go 1.27.0 encoding/gob/type.go:321–326. An unseen array is marked
before visiting its element. Writing the first mark to a nil map panics. -/
def arrayTypeSafeString (a : ArrayDescriptor) (tail : List ArrayDescriptor) (leaf : String)
    (seen : Option ArraySeen) : Except Unit (String × ArraySeen) :=
  match seen with
  | none => .error ()
  | some present => .ok (arrayWalk leaf present (a :: tail))

theorem arrayTypeSafeString_nilMap (a : ArrayDescriptor) (tail : List ArrayDescriptor)
    (leaf : String) : arrayTypeSafeString a tail leaf none = .error () := rfl

theorem arrayTypeSafeString_seenRoot (a : ArrayDescriptor) (tail : List ArrayDescriptor)
    (leaf : String) (seen : ArraySeen) (found : seen a.typeId = some true) :
    arrayTypeSafeString a tail leaf (some seen) = .ok (a.name, seen) := by
  simp [arrayTypeSafeString, arrayWalk, found]

private theorem arrayWalk_prefix (leaf : String) (seen : ArraySeen) (chain tail : List ArrayDescriptor)
    (fresh : ∀ a ∈ chain, seen a.typeId ≠ some true)
    (unique : (chain.map ArrayDescriptor.typeId).Nodup) :
    arrayWalk leaf seen (chain ++ tail) =
      let marked : ArraySeen := fun id =>
        if id ∈ chain.map ArrayDescriptor.typeId then some true else seen id
      let (text, after) := arrayWalk leaf marked tail
      ((chain.map (fun d => "[" ++ toString d.length ++ "]")).foldr (· ++ ·) "" ++ text, after) := by
  induction chain generalizing seen with
  | nil => simp
  | cons a rest ih =>
    have rootFresh := fresh a (List.mem_cons_self ..)
    have ⟨rootUnique, restUnique⟩ := List.nodup_cons.mp unique
    have restFresh (b : ArrayDescriptor) (member : b ∈ rest) :
        markArray seen a.typeId b.typeId ≠ some true := by
      have different : b.typeId ≠ a.typeId := fun same =>
        rootUnique (List.mem_map.mpr ⟨b, member, same⟩)
      simp [markArray, different, fresh b (List.mem_cons_of_mem _ member)]
    have marks : (fun id =>
        if id ∈ rest.map ArrayDescriptor.typeId then some true else markArray seen a.typeId id) =
      (fun id =>
        if id ∈ (a :: rest).map ArrayDescriptor.typeId then some true else seen id) := by
      funext id
      by_cases last : id ∈ rest.map ArrayDescriptor.typeId <;>
        simp [markArray, last]
    simp only [List.cons_append, arrayWalk, rootFresh, ite_false, ih _ restFresh restUnique, marks]
    cases arrayWalk leaf _ tail <;> simp [arrayHeading, String.append_assoc]

theorem arrayTypeSafeString_distinct (a : ArrayDescriptor) (tail : List ArrayDescriptor)
    (leaf : String) (seen : ArraySeen)
    (fresh : ∀ d ∈ a :: tail, seen d.typeId ≠ some true)
    (unique : ((a :: tail).map ArrayDescriptor.typeId).Nodup) :
    arrayTypeSafeString a tail leaf (some seen) =
      .ok (((a :: tail).map (fun d => "[" ++ toString d.length ++ "]")).foldr (· ++ ·) "" ++ leaf,
        fun id => if id ∈ (a :: tail).map ArrayDescriptor.typeId then some true else seen id) := by
  have display := arrayWalk_prefix leaf seen (a :: tail) [] fresh unique
  simpa [arrayTypeSafeString, arrayWalk] using congrArg (Except.ok (ε := Unit)) display

/-- If the entire fresh prefix is traversed, the first revisited descriptor
supplies its name without rendering or marking anything beyond it. -/
theorem arrayTypeSafeString_revisit (a repeated : ArrayDescriptor) (visitedChain tail : List ArrayDescriptor)
    (leaf : String) (seen : ArraySeen)
    (fresh : ∀ d ∈ a :: visitedChain, seen d.typeId ≠ some true)
    (unique : ((a :: visitedChain).map ArrayDescriptor.typeId).Nodup)
    (visited : seen repeated.typeId = some true ∨
      repeated.typeId ∈ (a :: visitedChain).map ArrayDescriptor.typeId) :
    arrayTypeSafeString a (visitedChain ++ repeated :: tail) leaf (some seen) =
      .ok (((a :: visitedChain).map (fun d => "[" ++ toString d.length ++ "]")).foldr (· ++ ·) "" ++ repeated.name,
        fun id => if id ∈ (a :: visitedChain).map ArrayDescriptor.typeId then some true else seen id) := by
  have display := arrayWalk_prefix leaf seen (a :: visitedChain) (repeated :: tail) fresh unique
  have found :
      (if repeated.typeId ∈ (a :: visitedChain).map ArrayDescriptor.typeId then some true
       else seen repeated.typeId) = some true := by
    rcases visited with known | marked
    · simp [known]
    · simp only [marked, ite_true]
  change Except.ok (arrayWalk leaf seen ((a :: visitedChain) ++ repeated :: tail)) = _
  rw [display]
  dsimp only
  rw [arrayWalk, ite_eq_left found]

end GoLean.Encoding.Gob
