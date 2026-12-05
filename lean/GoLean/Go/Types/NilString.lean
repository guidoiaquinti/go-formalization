namespace GoLean.Go.Types.NilString

structure ObjectView where
  name : String
  typePresent : Bool
  inPackageScope : Bool

/-- The Nil formatting branch returns before the general object formatter
can emit a name, package qualification, or rendered type. -/
def nilString : Option ObjectView → Except Unit String
  | none => .error ()
  | some _ => .ok "nil"

theorem nilString_present (obj : ObjectView) :
    nilString (some obj) = .ok "nil" := rfl

theorem nilString_missing :
    nilString none = .error () := rfl

end GoLean.Go.Types.NilString
