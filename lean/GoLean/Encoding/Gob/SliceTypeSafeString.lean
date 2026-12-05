import GoLean.Encoding.Gob.SliceTypeString

namespace GoLean.Encoding.Gob

/-- A missing key differs from a stored false value, even though neither
causes cycle detection. An absent outer option represents a nil Go map. -/
abbrev SliceSeen := Nat → Option Bool

private def markSlice (seen : SliceSeen) (id : Nat) : SliceSeen :=
  fun key => if key = id then some true else seen key

private def sliceWalk (leaf : String) (seen : SliceSeen) :
    List SliceDescriptor → String × SliceSeen
  | [] => (leaf, seen)
  | a :: tail =>
    if seen a.typeId = some true then (a.name, seen)
    else
      let (text, after) := sliceWalk leaf (markSlice seen a.typeId) tail
      ("[]" ++ text, after)

/-- Go 1.27.0 encoding/gob/type.go:401–407. An unseen slice is marked
before visiting its element. Writing the first mark to a nil map panics. -/
def sliceTypeSafeString (a : SliceDescriptor) (tail : List SliceDescriptor) (leaf : String)
    (seen : Option SliceSeen) : Except Unit (String × SliceSeen) :=
  match seen with
  | none => .error ()
  | some present => .ok (sliceWalk leaf present (a :: tail))

theorem sliceTypeSafeString_nilMap (a : SliceDescriptor) (tail : List SliceDescriptor)
    (leaf : String) : sliceTypeSafeString a tail leaf none = .error () := rfl

theorem sliceTypeSafeString_seenRoot (a : SliceDescriptor) (tail : List SliceDescriptor)
    (leaf : String) (seen : SliceSeen) (found : seen a.typeId = some true) :
    sliceTypeSafeString a tail leaf (some seen) = .ok (a.name, seen) := by
  simp [sliceTypeSafeString, sliceWalk, found]

private theorem sliceWalk_prefix (leaf : String) (seen : SliceSeen) (chain tail : List SliceDescriptor)
    (fresh : ∀ a ∈ chain, seen a.typeId ≠ some true)
    (unique : (chain.map SliceDescriptor.typeId).Nodup) :
    sliceWalk leaf seen (chain ++ tail) =
      let marked : SliceSeen := fun id =>
        if id ∈ chain.map SliceDescriptor.typeId then some true else seen id
      let (text, after) := sliceWalk leaf marked tail
      ((List.replicate chain.length "[]").foldr (· ++ ·) "" ++ text, after) := by
  induction chain generalizing seen with
  | nil => simp
  | cons a rest ih =>
    have rootFresh := fresh a (List.mem_cons_self ..)
    have ⟨rootUnique, restUnique⟩ := List.nodup_cons.mp unique
    have restFresh (b : SliceDescriptor) (member : b ∈ rest) :
        markSlice seen a.typeId b.typeId ≠ some true := by
      have different : b.typeId ≠ a.typeId := fun same =>
        rootUnique (List.mem_map.mpr ⟨b, member, same⟩)
      simp [markSlice, different, fresh b (List.mem_cons_of_mem _ member)]
    have marks : (fun id =>
        if id ∈ rest.map SliceDescriptor.typeId then some true else markSlice seen a.typeId id) =
      (fun id =>
        if id ∈ (a :: rest).map SliceDescriptor.typeId then some true else seen id) := by
      funext id
      by_cases last : id ∈ rest.map SliceDescriptor.typeId <;>
        simp [markSlice, last]
    simp only [List.cons_append, sliceWalk, rootFresh, ite_false, ih _ restFresh restUnique, marks]
    cases sliceWalk leaf _ tail <;> simp [List.replicate_succ, String.append_assoc]

theorem sliceTypeSafeString_distinct (a : SliceDescriptor) (tail : List SliceDescriptor)
    (leaf : String) (seen : SliceSeen)
    (fresh : ∀ d ∈ a :: tail, seen d.typeId ≠ some true)
    (unique : ((a :: tail).map SliceDescriptor.typeId).Nodup) :
    sliceTypeSafeString a tail leaf (some seen) =
      .ok ((List.replicate (tail.length + 1) "[]").foldr (· ++ ·) "" ++ leaf,
        fun id => if id ∈ (a :: tail).map SliceDescriptor.typeId then some true else seen id) := by
  have display := sliceWalk_prefix leaf seen (a :: tail) [] fresh unique
  simpa [sliceTypeSafeString, sliceWalk] using congrArg (Except.ok (ε := Unit)) display

/-- If the entire fresh prefix is traversed, the first revisited descriptor
supplies its name without rendering or marking anything beyond it. -/
theorem sliceTypeSafeString_revisit (a repeated : SliceDescriptor) (visitedChain tail : List SliceDescriptor)
    (leaf : String) (seen : SliceSeen)
    (fresh : ∀ d ∈ a :: visitedChain, seen d.typeId ≠ some true)
    (unique : ((a :: visitedChain).map SliceDescriptor.typeId).Nodup)
    (visited : seen repeated.typeId = some true ∨
      repeated.typeId ∈ (a :: visitedChain).map SliceDescriptor.typeId) :
    sliceTypeSafeString a (visitedChain ++ repeated :: tail) leaf (some seen) =
      .ok ((List.replicate (visitedChain.length + 1) "[]").foldr (· ++ ·) "" ++ repeated.name,
        fun id => if id ∈ (a :: visitedChain).map SliceDescriptor.typeId then some true else seen id) := by
  have display := sliceWalk_prefix leaf seen (a :: visitedChain) (repeated :: tail) fresh unique
  have found :
      (if repeated.typeId ∈ (a :: visitedChain).map SliceDescriptor.typeId then some true
       else seen repeated.typeId) = some true := by
    rcases visited with known | marked
    · simp [known]
    · simp only [marked, ite_true]
  change Except.ok (sliceWalk leaf seen ((a :: visitedChain) ++ repeated :: tail)) = _
  rw [display]
  dsimp only
  rw [sliceWalk, ite_eq_left found]
  rfl

end GoLean.Encoding.Gob
