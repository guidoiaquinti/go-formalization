import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:81–97. Flag results appear in callback order
(space, plus, minus, hash, zero). Width and precision carry presence flags. -/
def formatString (flags : List Bool) (width precision : Option Int) (verb : Int) : List Nat :=
  let flagBytes := ([32, 43, 45, 35, 48].zip flags).filterMap fun (c, present) =>
    if present then some c else none
  let digits := fun n : Int => (toString n).toUTF8.data.toList.map UInt8.toNat
  let w := (width.map digits).getD []
  let p := (precision.map (fun n => 46 :: digits n)).getD []
  GoLean.Unicode.Utf8.appendRune (37 :: (flagBytes ++ w ++ p)) verb

theorem formatString_allFlags :
    formatString [true,true,true,true,true] none none 100 = [37,32,43,45,35,48,100] := rfl

end GoLean.Fmt
