import GoLean.Encoding.Gob.ErrorWrapper

namespace GoLean.Encoding.Gob

inductive RecoveredError (Error Foreign : Type) where
  | none
  | wrapped (value : GobError Error)
  | foreign (value : Foreign)

inductive CatchErrorStatus (Foreign : Type) where
  | returned
  | nilDestination
  | repanicked (value : Foreign)

/-- Go 1.27.0 encoding/gob/error.go:34–42. A missing slot represents
    a nil *error, separately from a slot containing a nil interface. -/
def gobCatchError {Error Foreign : Type} (slot : Option Error) (event : RecoveredError Error Foreign) :
    CatchErrorStatus Foreign × Option Error :=
  match event with
  | .none => (.returned, slot)
  | .foreign value => (.repanicked value, slot)
  | .wrapped wrapped =>
    match slot with
    | none => (.nilDestination, none)
    | some _ => (.returned, some wrapped.err)

theorem gobCatchError_noPanic {Error Foreign : Type} (slot : Option Error) :
    gobCatchError (Foreign := Foreign) slot .none = (.returned, slot) := rfl

theorem gobCatchError_foreign {Error Foreign : Type} (slot : Option Error) (value : Foreign) :
    gobCatchError slot (.foreign value) = (.repanicked value, slot) := rfl

theorem gobCatchError_wrapped {Error Foreign : Type} (prior payload : Error) :
    gobCatchError (Foreign := Foreign) (some prior) (.wrapped ⟨payload⟩) =
      (.returned, some payload) := rfl

theorem gobCatchError_nilDestination {Error Foreign : Type} (payload : Error) :
    gobCatchError (Foreign := Foreign) none (.wrapped ⟨payload⟩) = (.nilDestination, none) := rfl

end GoLean.Encoding.Gob
