namespace GoLean.Encoding.Binary

inductive FastKind
  | bool | int8 | uint8 | int16 | uint16 | int32 | uint32 | int64 | uint64
  | float32 | float64 | unsupported
  deriving DecidableEq

def fastWidth : FastKind → Nat
  | .bool | .int8 | .uint8 => 1
  | .int16 | .uint16 => 2
  | .int32 | .uint32 | .float32 => 4
  | .int64 | .uint64 | .float64 => 8
  | .unsupported => 0

structure ByteView where
  backing : List (BitVec 8)
  length : Nat
  nilSlice : Bool

inductive FastData
  | atom (kind : FastKind)
  | pointer (kind : FastKind)
  | elements (kind : FastKind) (length : Nat)
  | bytes (view : ByteView)
  | unsupported

def intDataSize : FastData → Nat × Option ByteView
  | .atom kind | .pointer kind => (fastWidth kind, none)
  | .elements kind length => (fastWidth kind * length, none)
  | .bytes bytes => (bytes.length, some bytes)
  | .unsupported => (0, none)

theorem intDataSize_byte_alias (view : ByteView) :
    intDataSize (.bytes view) = (view.length, some view) := rfl

theorem intDataSize_pointer (kind : FastKind) :
    intDataSize (.pointer kind) = intDataSize (.atom kind) := rfl

theorem intDataSize_unsupported : intDataSize .unsupported = (0, none) := rfl

private def widthSpec (kind : FastKind) : Nat :=
  if kind ∈ [FastKind.bool, .int8, .uint8] then 1
  else if kind ∈ [FastKind.int16, .uint16] then 2
  else if kind ∈ [FastKind.int32, .uint32, .float32] then 4
  else if kind ∈ [FastKind.int64, .uint64, .float64] then 8
  else 0

private theorem width_spec (kind : FastKind) : fastWidth kind = widthSpec kind := by
  cases kind <;> decide

/-- Every fast-path shape has a fixed scalar width or uses the length of
its byte view. Only a predeclared byte view returns its original alias. -/
theorem intDataSize_spec (data : FastData) :
    intDataSize data =
      match data with
      | .atom kind | .pointer kind => (widthSpec kind, none)
      | .elements kind length => (length * widthSpec kind, none)
      | .bytes view => (view.length, some view)
      | .unsupported => (0, none) := by
  cases data <;> simp [intDataSize, width_spec, Nat.mul_comm]

end GoLean.Encoding.Binary
