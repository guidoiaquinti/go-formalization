namespace GoLean.Go.Types.CompositeKind

inductive UnderlyingKind where
  | basic
  | array
  | slice
  | struct
  | pointer
  | signature
  | interface
  | map
  | channel
  | tuple
  | union

/-- Go 1.27.0, go/types/operand.go:251–277. The input describes
the result of calling Underlying on a genuine Go type descriptor. -/
def compositeKind : UnderlyingKind → String
  | .basic => ""
  | .array => "array"
  | .slice => "slice"
  | .struct => "struct"
  | .pointer => "pointer"
  | .signature => "func"
  | .interface => "interface"
  | .map => "map"
  | .channel => "chan"
  | .tuple => "tuple"
  | .union => "union"

private def kindIndex : UnderlyingKind → Nat
  | .basic => 0
  | .array => 1
  | .slice => 2
  | .struct => 3
  | .pointer => 4
  | .signature => 5
  | .interface => 6
  | .map => 7
  | .channel => 8
  | .tuple => 9
  | .union => 10

theorem compositeKind_spec (kind : UnderlyingKind) :
    compositeKind kind =
      (["", "array", "slice", "struct", "pointer", "func", "interface", "map",
        "chan", "tuple", "union"][kindIndex kind]?).getD "" := by
  cases kind <;> rfl

end GoLean.Go.Types.CompositeKind
