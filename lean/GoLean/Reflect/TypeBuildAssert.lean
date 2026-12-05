namespace GoLean.Reflect

structure MemberLayout where
  size : Nat
  align : Nat
  comparable : Bool

private def alignUp (size alignment : Nat) : Nat :=
  (size+alignment-1)/alignment*alignment

structure StructLayout where
  size : Nat
  align : Nat
  offsets : List Nat
  comparable : Bool
  deriving DecidableEq

/-- Go 1.27.0, reflect/type.go:2256–2490. The profile supplies bounded
field descriptors; named validation failures are separate fixture shapes. -/
def structOf (members : List MemberLayout) (error : Option String) : Except String StructLayout := Id.run do
  if let some msg := error then return .error msg
  let mut result : StructLayout := ⟨0,1,[],true⟩
  for f in members do
    let pos := alignUp result.size f.align
    result := ⟨pos+f.size,max result.align f.align,result.offsets ++ [pos],result.comparable && f.comparable⟩
  let lastZero := (members.getLast?.map (·.size == 0)).getD false
  let size := result.size + if lastZero && result.size > 0 then 1 else 0
  return .ok {result with size := alignUp size result.align}

/-- Go 1.27.0, reflect/value.go:3108–3113. Only aligned owned storage
with sufficient extent is supplied for successful nonempty calls. -/
def sliceAt (nilPtr : Bool) (length : Int) : Except String (Nat × Bool) :=
  if length < 0 then .error "negative"
  else if nilPtr && length != 0 then .error "nil-pointer"
  else .ok (length.toNat,nilPtr)

/-- Go 1.27.0, reflect/value.go:1529–1601. Token 0 denotes an invalid
Value, token 1 a valid nil interface, and larger tokens dynamic identities. -/
def typeAssert (dynamic target : Nat) (hidden : Bool) (data : String) : Except String (Option String) :=
  if dynamic == 0 then .error "invalid"
  else if hidden then .error "readonly"
  else if dynamic == 1 then .ok none
  else if target == 0 || target == dynamic || target == 9 && [3,4].contains dynamic then .ok (some data)
  else .ok none

theorem structOf_empty : structOf [] none = .ok ⟨0,1,[],true⟩ := rfl
theorem sliceAt_nil : sliceAt true 0 = .ok (0,true) := rfl
theorem typeAssert_nil_interface (target : Nat) (data : String) :
    typeAssert 1 target false data = .ok none := rfl

end GoLean.Reflect
