import GoLean.Reflect.TypeOverflowFloat

namespace GoLean.Reflect.TypeOverflowComplex

open GoLean.Reflect.TypeOverflowFloat (typeOverflowFloat typeOverflowFloat_narrow)

inductive Descriptor where
  | complex64
  | complex128
  | other (name : String)

private def componentOverflows (bits : BitVec 64) : Bool :=
  (typeOverflowFloat .float32 bits).toOption.getD false

/-- Go 1.27.0, src/reflect/type.go:860–869. Narrow complex values
overflow if either component passes the shared binary32 overflow predicate. -/
def typeOverflowComplex (descriptor : Descriptor) (real imag : BitVec 64) : Except String Bool :=
  match descriptor with
  | .complex64 => .ok (componentOverflows real || componentOverflows imag)
  | .complex128 => .ok false
  | .other name => .error ("reflect: OverflowComplex of non-complex type " ++ name)

def finiteOutsideFloat32 (bits : BitVec 64) : Prop :=
  let magnitude := (bits.setWidth 63).toNat
  let exponent := magnitude / 2^52
  let fraction := magnitude % 2^52
  exponent < 2047 ∧
    (1150 < exponent ∨ (exponent = 1150 ∧ 2^52 - 2^29 < fraction))

private theorem component_spec (bits : BitVec 64) :
    componentOverflows bits = true ↔ finiteOutsideFloat32 bits := by
  unfold finiteOutsideFloat32
  rw [← typeOverflowFloat_narrow]
  simp [componentOverflows, typeOverflowFloat, Except.toOption]

theorem typeOverflowComplex_narrow (real imag : BitVec 64) :
    typeOverflowComplex .complex64 real imag = .ok true ↔
      finiteOutsideFloat32 real ∨ finiteOutsideFloat32 imag := by
  simp [typeOverflowComplex, Bool.or_eq_true, component_spec]

theorem typeOverflowComplex_wide (real imag : BitVec 64) :
    typeOverflowComplex .complex128 real imag = .ok false := rfl

theorem typeOverflowComplex_rejects (name : String) (real imag : BitVec 64) :
    typeOverflowComplex (.other name) real imag =
      .error ("reflect: OverflowComplex of non-complex type " ++ name) := rfl

end GoLean.Reflect.TypeOverflowComplex
