namespace GoLean.Runtime.FrameSymbolName

/-- The selected raw name projects the result of unwinding and name-table lookup. -/
def symbolName (display : List Nat) (resolved : Option (List Nat)) : List Nat :=
  match resolved with
  | none => display
  | some raw => raw

theorem symbolName_missing (display : List Nat) :
    symbolName display none = display := rfl

theorem symbolName_resolved (display raw : List Nat) :
    symbolName display (some raw) = raw := rfl

end GoLean.Runtime.FrameSymbolName
