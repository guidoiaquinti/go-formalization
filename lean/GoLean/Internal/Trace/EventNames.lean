namespace GoLean.Internal.Trace.TraceV2

/-- Extensional map lookup. Each later occurrence replaces the value for the
same name, and the index is narrowed to the underlying uint8 event type. -/
def eventNames [BEq α] (names : List α) (query : α) : Option (BitVec 8) :=
  names.zipIdx.foldl (fun found (name, index) =>
    if name == query then some (BitVec.ofNat 8 index) else found) none

theorem eventNames_empty [BEq α] (query : α) :
    eventNames [] query = none := rfl

theorem eventNames_singleton [BEq α] [LawfulBEq α] (name : α) :
    eventNames [name] name = some 0 := by
  simp [eventNames, List.zipIdx]

end GoLean.Internal.Trace.TraceV2
