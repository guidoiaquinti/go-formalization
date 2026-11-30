namespace GoLean.Go.Types.InfoLookups

/-- A nonnil Go Object interface, including an interface with a typed nil pointer. -/
structure Object where
  identity : Nat
  type : Option Nat
  packageName : Option Nat

def recordTypes (allocated : Bool) : Bool := allocated

/-- Defs takes precedence when its returned interface is nonnil. -/
def objectOf (defn use : Option Object) : Option Object := defn.orElse (fun _ => use)

/-- A present map entry may contain a nil type and still suppress the fallback.
    In the result, none denotes a panic through a typed-nil object. -/
def typeOf (entry : Option Nat) (liveIdentifier : Bool) (defn use : Option Object) : Option Nat :=
  match entry with
  | some ty => some ty
  | none =>
    if liveIdentifier then
      match objectOf defn use with
      | some obj => obj.type
      | none => some 0
    else some 0

def pkgNameOf (hasName : Bool) (defn implicit : Option Object) : Option Nat :=
  (if hasName then defn else implicit).bind Object.packageName

theorem recordTypes_empty : recordTypes false = false := rfl
theorem recordTypes_allocated : recordTypes true = true := rfl

theorem objectOf_def (d : Object) (u : Option Object) : objectOf (some d) u = some d := rfl
theorem objectOf_use (u : Option Object) : objectOf none u = u := rfl

theorem typeOf_present (ty : Nat) (id : Bool) (d u : Option Object) :
    typeOf (some ty) id d u = some ty := rfl

theorem typeOf_fallback (d : Object) (u : Option Object) :
    typeOf none true (some d) u = d.type := rfl

theorem pkgNameOf_named (d i : Option Object) : pkgNameOf true d i = d.bind Object.packageName := rfl
theorem pkgNameOf_implicit (d i : Option Object) : pkgNameOf false d i = i.bind Object.packageName := rfl

end GoLean.Go.Types.InfoLookups
