namespace GoLean.Reflect

/-- Stable structural type identities in the comparison. Atom identities
distinguish named types even when they share an underlying kind. -/
inductive TypeIdentity
  | atom (id : Nat)
  | array (extent : Nat) (elem : TypeIdentity)
  | slice (elem : TypeIdentity)
  deriving DecidableEq

/-- Go 1.27.0, reflect/type.go:2130–2161. The cache and known-type
branches converge on the same slice identity. None denotes nil input. -/
def sliceOf (elem : Option TypeIdentity) : Option TypeIdentity := elem.map .slice

/-- Go 1.27.0, reflect/type.go:1367–1369. The source supplies the
dynamic descriptor, which is absent for a nil interface. -/
def typeOf (dynamicType : Option TypeIdentity) : Option TypeIdentity := dynamicType

/-- Go 1.27.0, reflect/type.go:1372–1375. Static descriptors always exist. -/
def typeFor (staticType : TypeIdentity) : TypeIdentity := staticType

/-- Go 1.27.0, reflect/type.go:1082–1084. -/
def structFieldIsExported (pkgPath : String) : Bool := pkgPath.isEmpty

/-- Go 1.27.0, reflect/value.go:344–346. Uses the address bit
projected from the value constructor. -/
def valueCanAddr (addressable : Bool) : Bool := addressable

/-- Go 1.27.0, reflect/value.go:1194–1200. -/
def valueCanComplex (kind : Nat) : Bool := kind == 15 || kind == 16

/-- Go 1.27.0, reflect/value.go:1374–1380. -/
def valueCanFloat (kind : Nat) : Bool := kind == 13 || kind == 14

theorem sliceOf_element (t : TypeIdentity) : sliceOf (some t) = some (.slice t) := rfl
theorem typeOf_nil : typeOf none = none := rfl
theorem typeFor_static (t : TypeIdentity) : typeFor t = t := rfl
theorem structFieldIsExported_empty : structFieldIsExported "" = true := rfl
theorem valueCanAddr_invalid : valueCanAddr false = false := rfl
theorem valueCanComplex_invalid : valueCanComplex 0 = false := rfl
theorem valueCanFloat_invalid : valueCanFloat 0 = false := rfl

end GoLean.Reflect
