namespace GoLean.Reflect

/-- Go 1.27.0, reflect/value.go:353–355, 1445–1452, 1475–1480,
and 2544–2551. The source fixtures supply the observable flag inputs. -/
def valueCanSet (addressable readOnly : Bool) : Bool := addressable && !readOnly
def valueCanInt (kind : Nat) : Bool := 2 ≤ kind && kind ≤ 6
def valueCanUint (kind : Nat) : Bool := 7 ≤ kind && kind ≤ 12
def valueCanInterface (valid readOnly : Bool) : Except String Bool :=
  if valid then .ok (!readOnly) else .error "value-error0"

/-- Go 1.27.0, reflect/value.go:269–277. The alias retains its
read-only status after pointer dereference. -/
def valueAddr (addressable readOnly : Bool) : Except String Bool :=
  if addressable then .ok readOnly else .error "unaddressable"

/-- Go 1.27.0, reflect/value.go:281–289. -/
def valueBool (kind : Nat) (stored : Bool) : Except String Bool :=
  if kind == 1 then .ok stored else .error s!"value-error{kind}"

/-- Go 1.27.0, reflect/value.go:298–324. Successful projections alias
the input storage when nonempty. -/
def valueBytes (kind elemKind : Nat) (addressable nil : Bool) (bytes : List Nat) :
    Except String (Bool × List Nat) :=
  if kind == 23 then
    if elemKind == 8 then .ok (nil,bytes) else .error "non-byte-slice"
  else if kind == 17 then
    if elemKind != 8 then .error "non-byte-array"
    else if !addressable then .error "unaddressable-array"
    else .ok (false,bytes)
  else .error s!"value-error{kind}"

/-- Go 1.27.0, reflect/value.go:3276–3296. The declared conversion
relation for this bounded type catalog is checked before the slice length. -/
def valueCanConvert (valid targetExists compatible : Bool) (minimum : Option Nat)
    (length : Nat) : Except String Bool :=
  if !valid then .error "type-error"
  else if !targetExists then .error "nil-target"
  else .ok (compatible && (minimum.map (fun n => decide (n ≤ length))).getD true)

theorem valueCanSet_readOnly (addr : Bool) : valueCanSet addr true = false := by cases addr <;> rfl
theorem valueCanInt_invalid : valueCanInt 0 = false := rfl
theorem valueCanUint_invalid : valueCanUint 0 = false := rfl
theorem valueCanInterface_invalid (ro : Bool) : valueCanInterface false ro = .error "value-error0" := rfl
theorem valueAddr_unaddressable (ro : Bool) : valueAddr false ro = .error "unaddressable" := rfl
theorem valueBool_underlying (b : Bool) : valueBool 1 b = .ok b := rfl
theorem valueBytes_unaddressable (bytes : List Nat) (nil : Bool) :
    valueBytes 17 8 false nil bytes = .error "unaddressable-array" := rfl
theorem valueCanConvert_short (n len : Nat) (short : len < n) :
    valueCanConvert true true true (some n) len = .ok false := by
  simp [valueCanConvert, Nat.not_le.mpr short]

end GoLean.Reflect
