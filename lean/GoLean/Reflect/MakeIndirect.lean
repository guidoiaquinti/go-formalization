namespace GoLean.Reflect.MakeIndirect

structure Shape where
  identity : Nat
  kind : Nat
  direction : Nat

structure Made where
  identity : Nat
  length : Int
  capacity : Int

/-- Go 1.27.0 src/reflect/value.go:3085–3102. Check kind and bounds in
source order, then observe the shape of the new zeroed slice. -/
def makeSlice (typ : Shape) (length capacity : Int) : Except Nat Made :=
  if typ.kind != 23 then .error 1
  else if length < 0 then .error 2
  else if capacity < 0 then .error 3
  else if length > capacity then .error 4
  else .ok ⟨typ.identity, length, capacity⟩

/-- Go 1.27.0 src/reflect/value.go:3115–3129. Enforce bidirectionality and
observe the initial empty channel and requested buffer capacity. -/
def makeChan (typ : Shape) (buffer : Int) : Except Nat Made :=
  if typ.kind != 18 then .error 5
  else if buffer < 0 then .error 6
  else if typ.direction != 3 then .error 7
  else .ok ⟨typ.identity, 0, buffer⟩

/-- Go 1.27.0 src/reflect/value.go:3138–3146. A map's initial size hint
does not affect its observable initial type or length. -/
def makeMapWithSize (typ : Shape) (_hint : Int) : Except Nat Made :=
  if typ.kind != 21 then .error 8 else .ok ⟨typ.identity, 0, 0⟩

/-- Go 1.27.0 src/reflect/value.go:3132–3134. Use a zero map size hint. -/
def makeMap (typ : Shape) : Except Nat Made := makeMapWithSize typ 0

inductive Value where
  | invalid
  | nonpointer (identity : Nat)
  | pointer (pointee : Option Nat)

/-- Go 1.27.0 src/reflect/value.go:3151–3156. Dereference a pointer
one level, preserving a nonpointer value or returning zero for nil. -/
def indirect : Value → Nat
  | .invalid => 0
  | .nonpointer identity => identity
  | .pointer pointee => pointee.getD 0

theorem makeSlice_negativeLength (typ : Shape) (length capacity : Int)
    (kind : typ.kind = 23) (negative : length < 0) :
    makeSlice typ length capacity = .error 2 := by simp [makeSlice, kind, negative]

theorem makeChan_negativeBuffer (typ : Shape) (buffer : Int)
    (kind : typ.kind = 18) (negative : buffer < 0) :
    makeChan typ buffer = .error 6 := by simp [makeChan, kind, negative]

theorem makeMapWithSize_hint (typ : Shape) (first second : Int) :
    makeMapWithSize typ first = makeMapWithSize typ second := rfl

theorem makeMap_zeroHint (typ : Shape) : makeMap typ = makeMapWithSize typ 0 := rfl

theorem indirect_nil : indirect (.pointer none) = 0 := rfl

end GoLean.Reflect.MakeIndirect
