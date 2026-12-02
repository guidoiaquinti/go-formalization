namespace GoLean.Encoding.Json

inductive SliceArshalerInput (α : Type) where
  | null
  | array (elements : List (α → α × Option String))
  | other

private def decodeSliceElements {α : Type} (zero : α) (merge legacyErrors : Bool)
    (pending : Option String) (backing : List α) :
    List (α → α × Option String) → List α × Option String
  | [] => ([], pending)
  | decode :: rest =>
    let previous := if merge then backing.head?.getD zero else zero
    let (value, err) := decode previous
    if err.isSome && !legacyErrors then ([value], err)
    else
      let (tail, status) := decodeSliceElements zero merge legacyErrors
        (pending.or err) (backing.drop 1) rest
      (value :: tail, status)

/-- Decode path in Go 1.27.0 arshal_default.go:1531–1607. The backing list
includes all reusable slots, including those outside the initial length.
Fresh capacity is zero. Element outcomes and successful token reads are
supplied. The result distinguishes nil from a non-nil empty slice. -/
def makeSliceArshaler {α : Type} (zero : α) (merge legacyErrors : Bool)
    (current : Option (List α)) (backing : List α) (input : SliceArshalerInput α) :
    Option (List α) × Option String :=
  match input with
  | .null => (none, none)
  | .other => (current, some "type")
  | .array elements =>
    let (values, err) := decodeSliceElements zero merge legacyErrors none backing elements
    (some values, err)

theorem makeSliceArshaler_empty {α : Type} (zero : α) (merge legacy : Bool)
    (current : Option (List α)) (backing : List α) :
    makeSliceArshaler zero merge legacy current backing (.array []) = (some [], none) := rfl

theorem makeSliceArshaler_modernError {α : Type} (zero value : α) (merge : Bool)
    (current : Option (List α)) (backing : List α)
    (rest : List (α → α × Option String)) (err : String) :
    makeSliceArshaler zero merge false current backing
      (.array ((fun _ => (value, some err)) :: rest)) = (some [value], some err) := rfl

end GoLean.Encoding.Json
