import GoDiff.Math.Bits.Tuple
import GoLean.Image.Uniform

open GoLean.Image

private def rectangleOutput (r : Rectangle) : String :=
  s!"{r.lower.x} {r.lower.y} {r.upper.x} {r.upper.y}"

private def colorOutput : UniformColor → String
  | .rgba64 r g b a => s!"rgba {r} {g} {b} {a}"
  | .callback _ => "callback"
  | .nilColor => "nil"

private def channelsOutput (values : Nat × Nat × Nat × Nat) : String :=
  let (r, g, b, a) := values
  s!"{r} {g} {b} {a}"

private def callOutput (render : α → String) (result : Nat × Except UniformFailure α) : String :=
  let text := match result.2 with
    | .ok value => render value
    | .error .nilColor => "nil-panic"
    | .error .callback => "callback-panic"
  s!"{result.1}:{text}"

private def modelOutput (result : Option Uniform) : String :=
  if result.isSome then "self" else "typed-nil"

def main : IO Unit := runTuple fun row => do
  if row == [0] then
    return s!"{rectangleOutput (uniformBounds none)} | {modelOutput (uniformColorModel none)}"
  let [mode, r, g, b, a, x, y] := row | throw (IO.userError "expected uniform color profile")
  let (r, g, b, a) := (r.toNat, g.toNat, b.toNat, a.toNat)
  let c : UniformColor :=
    if mode == 1 then .rgba64 r g b a
    else if mode == 2 then .callback (some (r, g, b, a))
    else if mode == 3 then .callback none else .nilColor
  let u := newUniform c
  let p := pt x y
  let rgba := callOutput channelsOutput (uniformRGBA u)
  let rgba64 := callOutput channelsOutput (uniformRGBA64At u p)
  let opacity := callOutput toString (uniformOpaque u)
  return s!"{colorOutput u.color} | {rectangleOutput (uniformBounds (some u))} | {modelOutput (uniformColorModel (some u))} | {colorOutput (uniformAt u p)} | {colorOutput (uniformConvert u (.callback none))} | {rgba} | {rgba64} | {opacity}"
