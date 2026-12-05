namespace GoLean.Go.Types.CheckerRecordCommaOk

inductive RecordType where
  | scalar (identity : Nat)
  | tuple (first second position : Nat)
  deriving DecidableEq, Repr

structure TypeRecord where
  mode : Nat
  value : Nat
  ty : RecordType
  deriving DecidableEq, Repr

abbrev Records := Option (List (Nat × TypeRecord))

private def replaceType (nodes : List (Nat × Nat)) (first second : Nat)
    (entry : Nat × TypeRecord) : Nat × TypeRecord :=
  match nodes.lookup entry.1 with
  | some position => (entry.1, {entry.2 with ty := .tuple first second position})
  | none => entry

/-- Go 1.27.0, go/types/recording.go:95–122. For a valid first result,
each existing entry on the parenthesis chain receives a tuple type
whose local variables share that entry's own source position. Node
identity, mode, and value survive the change. -/
def checkerRecordCommaOkTypes (records : Records) (validFirst : Bool) (first second : Nat)
    (nodes : List (Nat × Nat)) : Records :=
  if validFirst then records.map (List.map (replaceType nodes first second)) else records

theorem checkerRecordCommaOkTypes_head (nodes : List (Nat × Nat)) (first second key pos : Nat)
    (entry : TypeRecord) (rest : List (Nat × TypeRecord))
    (position : nodes.lookup key = some pos) :
    checkerRecordCommaOkTypes (some ((key, entry) :: rest)) true first second nodes =
      (checkerRecordCommaOkTypes (some rest) true first second nodes).map
        (fun tail => (key, {entry with ty := .tuple first second pos}) :: tail) := by
  simp [checkerRecordCommaOkTypes, replaceType, position]

theorem checkerRecordCommaOkTypes_unrelated (nodes : List (Nat × Nat)) (first second key : Nat)
    (entry : TypeRecord) (rest : List (Nat × TypeRecord))
    (outside : nodes.lookup key = none) :
    checkerRecordCommaOkTypes (some ((key, entry) :: rest)) true first second nodes =
      (checkerRecordCommaOkTypes (some rest) true first second nodes).map
        (fun tail => (key, entry) :: tail) := by
  simp [checkerRecordCommaOkTypes, replaceType, outside]

theorem checkerRecordCommaOkTypes_disabled (valid : Bool) (first second : Nat)
    (nodes : List (Nat × Nat)) :
    checkerRecordCommaOkTypes none valid first second nodes = none := by
  cases valid <;> rfl

theorem checkerRecordCommaOkTypes_invalid (records : Records) (first second : Nat)
    (nodes : List (Nat × Nat)) :
    checkerRecordCommaOkTypes records false first second nodes = records := rfl

end GoLean.Go.Types.CheckerRecordCommaOk
