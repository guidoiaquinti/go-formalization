namespace GoLean.Encoding.Json

inductive PointerInput (α : Type) where
  | nullToken (read : Except String Unit)
  | other (decode : α → α × Option String)

/-- Go 1.27.0 arshal_default.go:1715–1793. Root, single-level pointers
under default options. The pointee codec and token reads are supplied.
The decoder result records whether it allocated a new pointee. -/
def makePointerArshaler {α : Type} (zero : α) (marshal : α → Except String String) :
    (Option α → Except String String) ×
      (Option α → PointerInput α → Option α × Bool × Option String) :=
  (fun ptr => match ptr with
    | none => .ok "null"
    | some value => marshal value,
   fun ptr input => match input with
    | .nullToken (.ok ()) => (none, false, none)
    | .nullToken (.error err) => (ptr, false, some err)
    | .other decode =>
      let (value, err) := decode (ptr.getD zero)
      (some value, ptr.isNone, err))

theorem makePointerArshaler_null {α : Type} (zero : α)
    (marshal : α → Except String String) (ptr : Option α) :
    (makePointerArshaler zero marshal).2 ptr (.nullToken (.ok ())) =
      (none, false, none) := rfl

theorem makePointerArshaler_retainsAllocationOnError {α : Type} (zero : α)
    (marshal : α → Except String String) (decode : α → α × Option String)
    (value : α) (err : String) (h : decode zero = (value, some err)) :
    (makePointerArshaler zero marshal).2 none (.other decode) =
      (some value, true, some err) := by
  simp [makePointerArshaler, h]

end GoLean.Encoding.Json
