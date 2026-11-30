namespace GoLean.Go.Constant

/-- The pinned marker bodies return no data and leave their receiver state unchanged.
    The parameter represents the receiver state observed by the caller. -/
def unknownValueMarker (state : Unit) : Unit := state
def boolValueMarker (state : Bool) : Bool := state
def stringValueMarker (state : Option (List Nat)) : Option (List Nat) := state
def int64ValueMarker (state : Int) : Int := state
def ratValueMarker (state : Int × Nat) : Int × Nat := state
def intValueMarker (state : Int) : Int := state
def floatValueMarker (state : Int × Nat) : Int × Nat := state
def complexValueMarker (state : Int × Int) : Int × Int := state

theorem unknownValueMarker_unchanged (state : Unit) : unknownValueMarker state = state := rfl
theorem boolValueMarker_unchanged (state : Bool) : boolValueMarker state = state := rfl
theorem stringValueMarker_unchanged (state : Option (List Nat)) : stringValueMarker state = state := rfl
theorem int64ValueMarker_unchanged (state : Int) : int64ValueMarker state = state := rfl
theorem ratValueMarker_unchanged (state : Int × Nat) : ratValueMarker state = state := rfl
theorem intValueMarker_unchanged (state : Int) : intValueMarker state = state := rfl
theorem floatValueMarker_unchanged (state : Int × Nat) : floatValueMarker state = state := rfl
theorem complexValueMarker_unchanged (state : Int × Int) : complexValueMarker state = state := rfl

end GoLean.Go.Constant
