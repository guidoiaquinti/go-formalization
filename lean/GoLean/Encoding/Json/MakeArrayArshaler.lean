namespace GoLean.Encoding.Json

inductive FixedArrayInput (α : Type) where
  | null
  | array (elements : List (α → α × Option String))
  | other

private def decodeFixedArray {α : Type} (zero : α) (merge anyLength legacyErrors : Bool)
    (pending : Option String) : List α → List (α → α × Option String) →
      List α × Option String
  | [], [] => ([], pending)
  | [], _ :: _ => ([], if anyLength then pending else some "overflow")
  | _ :: rest, [] =>
    (List.replicate (rest.length + 1) zero, if anyLength then pending else some "underflow")
  | old :: rest, decode :: remaining =>
    let (value, err) := decode (if merge then old else zero)
    if err.isSome && !legacyErrors then (value :: rest, err)
    else
      let (tail, status) := decodeFixedArray zero merge anyLength legacyErrors
        (pending.or err) rest remaining
      (value :: tail, status)

/-- Decode path in Go 1.27.0 arshal_default.go:1650–1712. The target list
represents a fixed-length array. Token reads, skips and closing succeed,
and supplied element errors are semantic. -/
def makeArrayArshaler {α : Type} (zero : α) (merge anyLength legacyErrors : Bool)
    (current : List α) (input : FixedArrayInput α) : List α × Option String :=
  match input with
  | .null => (if merge then current else List.replicate current.length zero, none)
  | .other => (current, some "type")
  | .array elements => decodeFixedArray zero merge anyLength legacyErrors none current elements

theorem makeArrayArshaler_emptyClears {α : Type} (zero first : α) (rest : List α)
    (merge legacy : Bool) :
    makeArrayArshaler zero merge false legacy (first :: rest) (.array []) =
      (List.replicate (rest.length + 1) zero, some "underflow") := rfl

theorem makeArrayArshaler_modernStops {α : Type} (zero first changed : α)
    (rest : List α) (elements : List (α → α × Option String))
    (merge anyLength : Bool) (err : String) :
    makeArrayArshaler zero merge anyLength false (first :: rest)
      (.array ((fun _ => (changed, some err)) :: elements)) =
      (changed :: rest, some err) := rfl

end GoLean.Encoding.Json
