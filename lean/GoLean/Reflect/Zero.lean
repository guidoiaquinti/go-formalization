namespace GoLean.Reflect.Zero

inductive Shape where
  | bool | signed | unsigned | float | complex | string | nilable
  | array (length : Nat) (element : Shape)
  | pair (first second : Shape)
  | emptyStruct

inductive Payload where
  | bool (value : Bool)
  | signed (value : Int)
  | unsigned (value : Nat)
  | float (bits : Nat)
  | complex (realBits imagBits : Nat)
  | string (value : String)
  | nilValue
  | array (elements : List Payload)
  | pair (first second : Payload)
  | emptyStruct

def zeroPayload : Shape → Payload
  | .bool => .bool false
  | .signed => .signed 0
  | .unsigned => .unsigned 0
  | .float => .float 0
  | .complex => .complex 0 0
  | .string => .string ""
  | .nilable => .nilValue
  | .array count element => .array (List.replicate count (zeroPayload element))
  | .pair first second => .pair (zeroPayload first) (zeroPayload second)
  | .emptyStruct => .emptyStruct

structure Result where
  descriptor : Nat
  payload : Payload
  canAddr : Bool
  canSet : Bool

/-- Go 1.27.0, src/reflect/value.go:3167–3187. Both direct values
and zeroed indirect backing storage give the same typed zero observation.
The descriptor tag identifies the input type independently of its shape. -/
def reflectZero (typ : Option (Nat × Shape)) : Except String Result :=
  match typ with
  | none => .error "reflect: Zero(nil)"
  | some (descriptor, shape) => .ok ⟨descriptor, zeroPayload shape, false, false⟩

theorem reflectZero_nil : reflectZero none = .error "reflect: Zero(nil)" := rfl

theorem reflectZero_descriptor (descriptor : Nat) (shape : Shape) :
    (reflectZero (some (descriptor, shape))).map
      (fun result => (result.descriptor, result.canAddr, result.canSet)) = .ok (descriptor, false, false) := rfl

theorem reflectZero_array (descriptor length : Nat) (element : Shape) :
    reflectZero (some (descriptor, .array length element)) =
      .ok ⟨descriptor, .array (List.replicate length (zeroPayload element)), false, false⟩ := rfl

theorem reflectZero_pair (descriptor : Nat) (first second : Shape) :
    reflectZero (some (descriptor, .pair first second)) =
      .ok ⟨descriptor, .pair (zeroPayload first) (zeroPayload second), false, false⟩ := rfl

theorem reflectZero_typed_nil (descriptor : Nat) :
    reflectZero (some (descriptor, .nilable)) = .ok ⟨descriptor, .nilValue, false, false⟩ := rfl

end GoLean.Reflect.Zero
