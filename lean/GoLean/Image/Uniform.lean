import GoLean.Image.Rectangle

namespace GoLean.Image

inductive UniformColor where
  | rgba64 (r g b a : Nat)
  | callback (result : Option (Nat × Nat × Nat × Nat))
  | nilColor

structure Uniform where
  color : UniformColor

inductive UniformFailure where
  | nilColor | callback

/-- Go 1.27.0 image/names.go:56–58. -/
def newUniform (c : UniformColor) : Uniform := ⟨c⟩

/-- Go 1.27.0 image/names.go:32–34. The model preserves the receiver. -/
def uniformColorModel (c : Option Uniform) : Option Uniform := c

/-- Go 1.27.0 image/names.go:36–38. The input color is ignored. -/
def uniformConvert (c : Uniform) (_ : UniformColor) : UniformColor := c.color

/-- Go 1.27.0 image/names.go:40. Does not read the receiver. -/
def uniformBounds (_ : Option Uniform) : Rectangle :=
  ⟨pt (-1000000000) (-1000000000), pt 1000000000 1000000000⟩

/-- Go 1.27.0 image/names.go:42. Coordinates do not affect the result. -/
def uniformAt (c : Uniform) (_ : Point) : UniformColor := c.color

/-- Go 1.27.0 image/names.go:28–30. Calls the stored color exactly once
when it is non-nil, even if the callback panics. -/
def uniformRGBA (c : Uniform) : Nat × Except UniformFailure (Nat × Nat × Nat × Nat) :=
  match c.color with
  | .rgba64 r g b a => (1, .ok (r, g, b, a))
  | .callback (some channels) => (1, .ok channels)
  | .callback none => (1, .error .callback)
  | .nilColor => (0, .error .nilColor)

/-- Go 1.27.0 image/names.go:44–47. Converts each uint32 result to uint16. -/
def uniformRGBA64At (c : Uniform) (_ : Point) :
    Nat × Except UniformFailure (Nat × Nat × Nat × Nat) :=
  let (calls, result) := uniformRGBA c
  (calls, result.map fun (r, g, b, a) => (r % 65536, g % 65536, b % 65536, a % 65536))

/-- Go 1.27.0 image/names.go:50–53. Compares full-width alpha. -/
def uniformOpaque (c : Uniform) : Nat × Except UniformFailure Bool :=
  let (calls, result) := uniformRGBA c
  (calls, result.map fun (_, _, _, a) => a == 65535)

theorem newUniform_keeps_color (c : UniformColor) : (newUniform c).color = c := rfl
theorem uniformColorModel_self (c : Option Uniform) : uniformColorModel c = c := rfl
theorem uniformConvert_constant (u : Uniform) (c : UniformColor) : uniformConvert u c = u.color := rfl
theorem uniformBounds_fixed (u : Option Uniform) :
    uniformBounds u = ⟨pt (-1000000000) (-1000000000), pt 1000000000 1000000000⟩ := rfl
theorem uniformAt_constant (u : Uniform) (p : Point) : uniformAt u p = u.color := rfl

theorem uniformRGBA_callback (r g b a : Nat) :
    uniformRGBA (newUniform (.callback (some (r, g, b, a)))) = (1, .ok (r, g, b, a)) := rfl

theorem uniformRGBA64At_narrows (r g b a : Nat) (p : Point) :
    uniformRGBA64At (newUniform (.callback (some (r, g, b, a)))) p =
      (1, .ok (r % 65536, g % 65536, b % 65536, a % 65536)) := rfl

theorem uniformOpaque_exact (r g b a : Nat) :
    uniformOpaque (newUniform (.callback (some (r, g, b, a)))) = (1, .ok (a == 65535)) := rfl

end GoLean.Image
