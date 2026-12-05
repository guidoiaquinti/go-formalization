namespace GoLean.Encoding.Gob

abbrev TypeInfoView := Nat → Option Nat

/-- Go 1.27.0 encoding/gob/type.go:708–714. A present initialization
    map takes priority even when it has no entry for the requested type.
    The published view projects one atomic load. -/
def gobLookupTypeInfo (initial : Option TypeInfoView) (published : TypeInfoView)
    (key : Nat) : Option Nat :=
  match initial with
  | some view => view key
  | none => published key

theorem gobLookupTypeInfo_initial (initial published : TypeInfoView) (key : Nat) :
    gobLookupTypeInfo (some initial) published key = initial key := rfl

theorem gobLookupTypeInfo_published (published : TypeInfoView) (key : Nat) :
    gobLookupTypeInfo none published key = published key := rfl

end GoLean.Encoding.Gob
