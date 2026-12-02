namespace GoLean.Encoding.Json

inductive DefaultArshalerKind where
  | bool | string | signed | unsigned | float | map | struct
  | slice (byteElement : Bool)
  | array (byteElement : Bool)
  | pointer | interface | unsupported

inductive DefaultArshalerFamily where
  | bool | string | signed | unsigned | float | map | struct
  | slice | array | byteSlice | byteArray | pointer | interface | invalid

/-- Dispatch in Go 1.27.0 arshal_default.go:89–123. Integer and floating
widths sharing a constructor are grouped. A byte element is determined by
its reflection kind, including defined types with underlying type uint8. -/
def makeDefaultArshaler : DefaultArshalerKind → DefaultArshalerFamily
  | .bool => .bool
  | .string => .string
  | .signed => .signed
  | .unsigned => .unsigned
  | .float => .float
  | .map => .map
  | .struct => .struct
  | .slice false => .slice
  | .slice true => .byteSlice
  | .array false => .array
  | .array true => .byteArray
  | .pointer => .pointer
  | .interface => .interface
  | .unsupported => .invalid

theorem makeDefaultArshaler_byteContainers :
    makeDefaultArshaler (.slice true) = .byteSlice ∧
      makeDefaultArshaler (.array true) = .byteArray ∧
      makeDefaultArshaler (.slice false) = .slice ∧
      makeDefaultArshaler (.array false) = .array :=
  ⟨rfl, rfl, rfl, rfl⟩

theorem makeDefaultArshaler_unsupported :
    makeDefaultArshaler .unsupported = .invalid := rfl

end GoLean.Encoding.Json
