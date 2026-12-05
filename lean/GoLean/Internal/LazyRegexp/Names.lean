namespace GoLean.Internal.LazyRegexp

/-- Names are supplied by the compiled regexp, including the reserved empty
name at index zero and empty slots for unnamed groups. -/
def subexpNames (compiledNames : List (List Nat)) : List (List Nat) := compiledNames

theorem subexpNames_preserves (compiledNames : List (List Nat)) :
    subexpNames compiledNames = compiledNames := rfl

end GoLean.Internal.LazyRegexp
