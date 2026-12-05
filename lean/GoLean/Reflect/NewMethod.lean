namespace GoLean.Reflect.NewMethod

structure PointerShape where
  elem : Nat
  address : Nat
  zeroed : Bool

/-- Go 1.27.0 src/reflect/value.go:3195–3208. A heap-allocatable type
yields a fresh pointer to its zero value. Address token 2 denotes new storage. -/
def newValue (typ : Option Nat) : Except Nat PointerShape :=
  match typ with
  | none => .error 1
  | some elem => .ok ⟨elem, 2, true⟩

/-- Go 1.27.0 src/reflect/value.go:3212–3216. Preserve the supplied
address, represented by 0 for nil and 1 for retained typed storage. -/
def newAt (typ : Option Nat) (address : Nat) : Except Nat PointerShape :=
  match typ with
  | none => .error 2
  | some elem => .ok ⟨elem, address, false⟩

/-- Go 1.27.0 src/reflect/type.go:487–489. An empty PkgPath marks an exported method. -/
def methodIsExported (pkgPath : List Nat) : Bool := pkgPath.isEmpty

theorem newValue_nil : newValue none = .error 1 := rfl

theorem newAt_address (elem address : Nat) : newAt (some elem) address = .ok ⟨elem, address, false⟩ :=
  rfl

theorem methodIsExported_empty : methodIsExported [] = true := rfl

end GoLean.Reflect.NewMethod
