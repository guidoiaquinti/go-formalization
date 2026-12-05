namespace GoLean.Reflect

inductive RelValue
  | invalid
  | number (type : Nat) (value : Int)
  | float (value : Int) (nan : Bool)
  | text (data : List Nat)
  | pointer (id : Nat)
  | opaque (type : Nat) (nil : Bool)
  | iface (contents : Option RelValue)
  | aggregate (type : Nat) (fields : List RelValue)
  | array (type : Nat) (elementKind : Nat) (elementComparable : Bool) (elements : List RelValue)

private def typeId : RelValue → Nat
  | .invalid => 0
  | .number t _ | .opaque t _ | .aggregate t _ | .array t _ _ _ => t
  | .float .. => 4
  | .text _ => 5
  | .pointer _ => 8
  | .iface _ => 11

/-- Go 1.27.0, reflect/value.go:3302–3334. In the array branch,
interface, array and struct element kinds are tested by iterating the
actual values, which succeeds vacuously for an empty array. All other
element kinds use static type comparability. -/
def valueComparable : Nat → RelValue → Bool
  | 0, _ => false
  | _, .invalid | _, .opaque .. => false
  | fuel+1, .iface (some v) => valueComparable fuel v
  | fuel+1, .aggregate _ fields => fields.all (valueComparable fuel)
  | fuel+1, .array _ kind comparable elements =>
    if [17,20,25].contains kind then elements.all (valueComparable fuel) else comparable
  | _, _ => true

private def unwrap : RelValue → RelValue
  | .iface v => v.getD .invalid
  | x => x

private def compareMembers (cmp : RelValue → RelValue → Except String Bool) :
    List RelValue → List RelValue → Except String Bool
  | x :: xs, y :: ys =>
    match cmp x y with
    | .error msg => .error msg
    | .ok false => .ok false
    | .ok true => compareMembers cmp xs ys
  | _, _ => .ok true

private def equality : Nat → RelValue → RelValue → Except String Bool
  | 0, _, _ => .error "depth"
  | fuel+1, a, b => Id.run do
    let a := unwrap a
    let b := unwrap b
    if typeId a != typeId b then return .ok false
    match a,b with
    | .invalid,.invalid => return .ok true
    | .number _ x,.number _ y => return .ok (x == y)
    | .float x n,.float y m => return .ok (!n && !m && x == y)
    | .text x,.text y => return .ok (x == y)
    | .pointer x,.pointer y => return .ok (x == y)
    | .opaque ..,.opaque .. => return .error "uncomparable"
    | .aggregate _ xs,.aggregate _ ys =>
      return compareMembers (equality fuel) xs ys
    | .array _ _ comparable xs,.array _ _ _ ys =>
      if xs.isEmpty && !comparable then return .error "uncomparable"
      return compareMembers (equality fuel) xs ys
    | _,_ => return .ok false

/-- Go 1.27.0, reflect/value.go:3344–3408. -/
def valueEqual (a b : RelValue) : Except String Bool := equality 8 a b

private def zero : Nat → RelValue → Bool
  | 0, _ => false
  | _, .number _ n => n == 0
  | _, .float n nan => n == 0 && !nan
  | _, .text bytes => bytes.isEmpty
  | _, .pointer id => id == 0
  | _, .opaque _ nil => nil
  | _, .iface v => v.isNone
  | fuel+1, .aggregate _ xs | fuel+1, .array _ _ _ xs => xs.all (zero fuel)
  | _, .invalid => false

/-- Go 1.27.0, reflect/value.go:1674–1738. -/
def valueIsZero (v : RelValue) : Except String Bool :=
  if typeId v == 0 then .error "invalid" else .ok (zero 8 v)

private def wire (xs : List Nat) : String := String.intercalate "." (xs.map toString)

private def runeBytes (n : Int) : List Nat :=
  if n < 0 then [239,191,189] else
    let k := n.toNat
    if k < 128 then [k] else [192 + k/64,128 + k%64]

/-- Go 1.27.0, reflect/value.go:3262–3272, 3412–3506. Finite
target catalog covering narrowing, text conversion and slice-to-array. -/
private def conversionPayload (shape target : Nat) (x : Int) (variant : Nat) (bytes : List Nat) :
    Except String String :=
  if target == 0 then .error "nil-target"
  else if shape == 0 then .error "invalid"
  else if target == 10 then .ok "boxed"
  else if shape == 2 || shape == 3 then
    if target == 2 then .ok (toString x)
    else if target == 3 then .ok (toString (x % 256))
    else if target == 4 then .ok (toString x)
    else if target == 5 then .ok (wire (runeBytes x))
    else .error "type"
  else if shape == 1 && target == 1 then .ok (toString (variant%2 != 0))
  else if shape == 4 then
    if target == 2 then .ok (toString (if variant < 2 then 0 else x))
    else if target == 3 then .ok (toString (if variant < 2 then 0 else x%256))
    else if target == 4 then .ok (if variant == 1 then "-0" else if variant == 2 then "nan" else toString (if variant == 0 then 0 else x))
    else .error "type"
  else if shape == 7 && target == 7 then .ok (if variant < 2 then "" else if variant == 2 then "65.233" else "-1")
  else if shape == 7 && target == 5 then
    .ok (if variant < 2 then "" else if variant == 2 then "65.195.169" else "239.191.189")
  else if shape == 5 then
    if target == 5 || target == 6 then .ok (wire bytes)
    else if target == 7 then .ok (if variant == 0 then "" else if variant == 1 then "65" else if variant == 2 then "233" else "65533")
    else .error "type"
  else if shape == 6 then
    if target == 5 || target == 6 then .ok (wire bytes)
    else if target == 8 || target == 9 then
      if bytes.length < 2 then .error "short-array" else .ok (wire (bytes.take 2))
    else .error "type"
  else if shape == 8 && target == 11 then .ok (if variant == 0 then "nil" else "live")
  else .error "type"

structure ConversionResult where
  target : Nat
  storage : String
  isNil : Bool
  payload : String

def valueConvert (shape target : Nat) (x : Int) (variant : Nat) (bytes : List Nat) :
    Except String ConversionResult := do
  let payload ← conversionPayload shape target x variant bytes
  let storage :=
    if target == 10 then "boxed"
    else if target == 9 || target == 11 || (shape == target && (target == 6 || target == 7)) then "alias"
    else if target == 8 || (shape == 5 && (target == 6 || target == 7)) ||
        (target == 5 && (shape == 6 || shape == 7)) then "copy"
    else "value"
  let isNil := variant == 0 &&
    ((shape == target && (target == 6 || target == 7)) || target == 11 || (target == 10 && shape == 11))
  return ⟨target, storage, isNil, payload⟩

theorem valueConvert_nil_slice :
    valueConvert 6 6 0 0 [] = .ok ⟨6, "alias", true, ""⟩ := rfl
theorem valueConvert_empty_slice :
    valueConvert 6 6 0 1 [] = .ok ⟨6, "alias", false, ""⟩ := rfl
theorem valueConvert_array_copy (a b : Nat) (rest : List Nat) :
    valueConvert 6 8 0 3 (a :: b :: rest) = .ok ⟨8, "copy", false, wire [a,b]⟩ := rfl
theorem valueConvert_array_alias (a b : Nat) (rest : List Nat) :
    valueConvert 6 9 0 3 (a :: b :: rest) = .ok ⟨9, "alias", false, wire [a,b]⟩ := rfl
theorem valueConvert_short_array (a : Nat) :
    valueConvert 6 8 0 2 [a] = .error "short-array" := rfl
theorem valueConvert_uint8 (x : Int) (variant : Nat) (bytes : List Nat) :
    valueConvert 2 3 x variant bytes = .ok ⟨3, "value", false, toString (x % 256)⟩ := by
  cases variant <;> rfl

theorem valueConvert_nil (shape : Nat) (x : Int) (v : Nat) (b : List Nat) :
    valueConvert shape 0 x v b = .error "nil-target" := rfl
theorem valueComparable_invalid : valueComparable 8 .invalid = false := rfl
theorem valueEqual_invalid : valueEqual .invalid .invalid = .ok true := rfl
theorem valueComparable_interface (fuel : Nat) (value : RelValue) :
    valueComparable (fuel+1) (.iface (some value)) = valueComparable fuel value := rfl

theorem valueComparable_struct (fuel identity : Nat) (fields : List RelValue) :
    valueComparable (fuel+1) (.aggregate identity fields) = fields.all (valueComparable fuel) := rfl

theorem valueComparable_empty_array (fuel identity kind : Nat) (elementComparable : Bool) :
    valueComparable (fuel+1) (.array identity kind elementComparable []) =
      ([17,20,25].contains kind || elementComparable) := by
  change (if [17,20,25].contains kind then true else elementComparable) =
    ([17,20,25].contains kind || elementComparable)
  cases ([17,20,25].contains kind) <;> rfl

theorem valueComparable_recursive_array (fuel identity kind : Nat) (elementComparable : Bool)
    (elements : List RelValue) (recursive : [17,20,25].contains kind) :
    valueComparable (fuel+1) (.array identity kind elementComparable elements) =
      elements.all (valueComparable fuel) := by
  change (if [17,20,25].contains kind then elements.all (valueComparable fuel) else elementComparable) =
    elements.all (valueComparable fuel)
  rw [recursive]
  rfl

theorem valueEqual_empty_uncomparable_array (identity kind : Nat) :
    valueEqual (.array identity kind false []) (.array identity kind false []) =
      .error "uncomparable" := by
  simp [valueEqual, equality, unwrap, typeId]

theorem valueEqual_different_dynamic_types (left right : RelValue)
    (different : typeId left ≠ typeId right) :
    valueEqual (.iface (some left)) (.iface (some right)) = .ok false := by
  simp [valueEqual, equality, unwrap, different]

private theorem equality_struct (fuel id : Nat) (left right : List RelValue) :
    equality (fuel+1) (.aggregate id left) (.aggregate id right) =
      compareMembers (equality fuel) left right := by
  simp [equality, unwrap, typeId]

private theorem equality_number (fuel id : Nat) (x y : Int) :
    equality (fuel+1) (.number id x) (.number id y) = .ok (x == y) := by
  simp [equality, unwrap, typeId]

private theorem equality_opaque (fuel id : Nat) (x y : Bool) :
    equality (fuel+1) (.opaque id x) (.opaque id y) = .error "uncomparable" := by
  simp [equality, unwrap, typeId]

theorem valueEqual_struct_short_circuit (structureId fieldType : Nat) (x y : Int)
    (left right : List RelValue) (different : x ≠ y) :
    valueEqual (.aggregate structureId (.number fieldType x :: left))
      (.aggregate structureId (.number fieldType y :: right)) = .ok false := by
  unfold valueEqual
  rw [show (8 : Nat) = 7+1 by rfl, equality_struct, compareMembers,
    show (7 : Nat) = 6+1 by rfl, equality_number]
  cases h : (x == y)
  · rfl
  · exact (different (beq_iff_eq.mp h)).elim

theorem valueEqual_struct_first_error (structureId fieldType : Nat) (nilLeft nilRight : Bool)
    (left right : List RelValue) :
    valueEqual (.aggregate structureId (.opaque fieldType nilLeft :: left))
      (.aggregate structureId (.opaque fieldType nilRight :: right)) = .error "uncomparable" := by
  unfold valueEqual
  rw [show (8 : Nat) = 7+1 by rfl, equality_struct, compareMembers,
    show (7 : Nat) = 6+1 by rfl, equality_opaque]

theorem valueIsZero_invalid : valueIsZero .invalid = .error "invalid" := rfl



theorem valueIsZero_nil_interface : valueIsZero (.iface none) = .ok true := rfl

theorem valueIsZero_nonnil_interface (value : RelValue) :
    valueIsZero (.iface (some value)) = .ok false := rfl

theorem valueIsZero_non_nan_zero : valueIsZero (.float 0 false) = .ok true := rfl

theorem valueIsZero_nan : valueIsZero (.float 0 true) = .ok false := rfl

theorem valueIsZero_struct (identity : Nat) (fields : List RelValue) (h : identity ≠ 0) :
    valueIsZero (.aggregate identity fields) = .ok (fields.all (zero 7)) := by
  simp [valueIsZero, typeId, h, zero]

theorem valueIsZero_array (identity length : Nat) (comparable : Bool)
    (fields : List RelValue) (h : identity ≠ 0) :
    valueIsZero (.array identity length comparable fields) = .ok (fields.all (zero 7)) := by
  simp [valueIsZero, typeId, h, zero]

theorem valueIsZero_nested_slices (secondNil : Bool) (slot : Option RelValue) :
    valueIsZero (.aggregate 23 [.array 24 6 false [.opaque 6 true, .opaque 6 secondNil],
      .iface slot]) = .ok (secondNil && slot.isNone) := by
  cases secondNil <;> cases slot <;> rfl

end GoLean.Reflect
