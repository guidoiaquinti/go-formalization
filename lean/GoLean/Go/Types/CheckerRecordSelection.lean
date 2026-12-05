namespace GoLean.Go.Types.CheckerRecordSelection

structure SelectionData where
  kind : Nat
  receiver : Nat
  object : Nat
  pathRef : Int
  pathLength : Nat
  indirect : Bool
  deriving DecidableEq, Repr

structure Info where
  uses : Option (List (Nat × Nat))
  selections : Option (List (Nat × SelectionData))
  deriving DecidableEq, Repr

private def put {Data : Type} (key : Nat) (value : Data) (old : List (Nat × Data)) :
    List (Nat × Data) :=
  (key, value) :: old.filter (fun entry => entry.1 != key)

/-- Go 1.27.0, go/types/recording.go:165–187. Store metadata on the
selector node and its object use on the selector's identifier node.
Absent maps stay absent. The path data denotes the supplied slice
reference and length. -/
def checkerRecordSelection (info : Info) (node identifier : Nat) (data : SelectionData) : Info :=
  ⟨info.uses.map (put identifier data.object), info.selections.map (put node data)⟩

theorem checkerRecordSelection_uses (selections : Option (List (Nat × SelectionData)))
    (uses : List (Nat × Nat)) (node identifier : Nat) (data : SelectionData) :
    (checkerRecordSelection ⟨some uses, selections⟩ node identifier data).uses =
      some ((identifier, data.object) :: uses.filter (fun old => old.1 != identifier)) := rfl

theorem checkerRecordSelection_selections (uses : Option (List (Nat × Nat)))
    (selections : List (Nat × SelectionData)) (node identifier : Nat) (data : SelectionData) :
    (checkerRecordSelection ⟨uses, some selections⟩ node identifier data).selections =
      some ((node, data) :: selections.filter (fun old => old.1 != node)) := rfl

theorem checkerRecordSelection_no_maps (node identifier : Nat) (data : SelectionData) :
    checkerRecordSelection ⟨none, none⟩ node identifier data = ⟨none, none⟩ := rfl

theorem checkerRecordSelection_no_cross_enable (node identifier : Nat) (data : SelectionData)
    (uses : List (Nat × Nat)) (selections : List (Nat × SelectionData)) :
    (checkerRecordSelection ⟨some uses, none⟩ node identifier data).selections = none ∧
    (checkerRecordSelection ⟨none, some selections⟩ node identifier data).uses = none := ⟨rfl, rfl⟩

end GoLean.Go.Types.CheckerRecordSelection
