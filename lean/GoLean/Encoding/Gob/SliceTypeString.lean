namespace GoLean.Encoding.Gob

structure SliceDescriptor where
  typeId : Nat
  name : String

private def sliceDisplay (leaf : String) (seen : List Nat) : List SliceDescriptor → String
  | [] => leaf
  | descriptor :: tail =>
    if descriptor.typeId ∈ seen then descriptor.name
    else "[]" ++ sliceDisplay leaf (descriptor.typeId :: seen) tail

/-- Go 1.27.0 encoding/gob/type.go:401–409. Start the slice display with a
fresh seen map. The chain contains consecutive slice descriptors up to a
repeat or a non-slice leaf whose own display text is supplied by the caller. -/
def sliceTypeString (root : SliceDescriptor) (tail : List SliceDescriptor) (leaf : String) : String :=
  sliceDisplay leaf [] (root :: tail)

private theorem sliceDisplay_prefix (leaf : String) (seen : List Nat)
    (chain tail : List SliceDescriptor) (fresh : ∀ d ∈ chain, d.typeId ∉ seen)
    (unique : (chain.map SliceDescriptor.typeId).Nodup) :
    sliceDisplay leaf seen (chain ++ tail) =
      (List.replicate chain.length "[]").foldr (· ++ ·) "" ++
        sliceDisplay leaf ((chain.map SliceDescriptor.typeId).reverse ++ seen) tail := by
  induction chain generalizing seen with
  | nil => simp
  | cons a rest ih =>
    have rootFresh := fresh a (List.mem_cons_self ..)
    have ⟨rootUnique, restUnique⟩ := List.nodup_cons.mp unique
    have restFresh (b : SliceDescriptor) (member : b ∈ rest) : b.typeId ∉ a.typeId :: seen := by
      intro clash
      rcases List.mem_cons.mp clash with same | prior
      · exact rootUnique (List.mem_map.mpr ⟨b, member, same⟩)
      · exact fresh b (List.mem_cons_of_mem _ member) prior
    simp [sliceDisplay, rootFresh, ih _ restFresh restUnique, List.replicate_succ, String.append_assoc]

theorem sliceTypeString_distinct (root : SliceDescriptor) (tail : List SliceDescriptor)
    (leaf : String) (unique : ((root :: tail).map SliceDescriptor.typeId).Nodup) :
    sliceTypeString root tail leaf =
      (List.replicate (tail.length + 1) "[]").foldr (· ++ ·) "" ++ leaf := by
  simpa [sliceTypeString, sliceDisplay] using
    sliceDisplay_prefix leaf [] (root :: tail) [] (by simp) unique

/-- Each fresh slice adds one pair of brackets. The first repeated descriptor
supplies its name and prevents any further traversal. -/
theorem sliceTypeString_revisit (root repeated : SliceDescriptor)
    (chain tail : List SliceDescriptor) (leaf : String)
    (unique : ((root :: chain).map SliceDescriptor.typeId).Nodup)
    (visited : repeated.typeId ∈ (root :: chain).map SliceDescriptor.typeId) :
    sliceTypeString root (chain ++ repeated :: tail) leaf =
      (List.replicate (chain.length + 1) "[]").foldr (· ++ ·) "" ++ repeated.name := by
  have display := sliceDisplay_prefix leaf [] (root :: chain) (repeated :: tail) (by simp) unique
  have found : repeated.typeId ∈ ((root :: chain).map SliceDescriptor.typeId).reverse ++ [] := by
    simpa only [List.append_nil, List.mem_reverse] using visited
  change sliceDisplay leaf [] ((root :: chain) ++ repeated :: tail) = _
  rw [display, sliceDisplay, ite_eq_left found]
  rfl

end GoLean.Encoding.Gob
