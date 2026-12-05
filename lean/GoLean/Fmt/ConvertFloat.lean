import GoLean.Fmt.ScannerClasses
import GoLean.Math.Ldexp
import GoLean.Strconv.ParseIntegers

namespace GoLean.Fmt

/-- The wrapper receives ParseFloat outcomes at its dependency boundary.
Each outcome contains the binary64 result and a status (success, syntax, range). -/
abbrev FloatParseBoundary := List Nat → Nat → Nat × Nat

/-- Go 1.27.0 fmt/scan.go:774–802. A lowercase p without x or X switches
to decimal mantissa parsing and a native-width decimal exponent. -/
def ssConvertFloat (parse : FloatParseBoundary) (wordSize bitSize : Nat)
    (text : List Nat) : Except (String × Nat × List Nat) Nat := do
  let splitAt := scanIndexRune text 112
  if splitAt ≥ 0 && !scanHasX text then
    let (word, status) := parse (text.take splitAt.toNat) bitSize
    if status != 0 then throw ("ParseFloat", status, text)
    let (exp, status) := GoLean.Strconv.ParseIntegers.atoi wordSize (text.drop (splitAt.toNat+1))
    match status with
    | .ok => return GoLean.Math.ldexp wordSize word exp
    | .range => throw ("Atoi", 2, text)
    | _ => throw ("Atoi", 1, text)
  else
    let (word, status) := parse text bitSize
    if status != 0 then throw ("ParseFloat", status, text) else return word

theorem ssConvertFloat_empty (parse : FloatParseBoundary) (wordSize bitSize : Nat) :
    ssConvertFloat parse wordSize bitSize [] =
      (let (word, status) := parse [] bitSize
       if status != 0 then .error ("ParseFloat", status, []) else .ok word) := rfl

theorem ssConvertFloat_exponent_error (parse : FloatParseBoundary) (bitSize word : Nat)
    (parsed : parse [49] bitSize = (word, 0)) :
    ssConvertFloat parse 64 bitSize [49,112] = .error ("Atoi", 1, [49,112]) := by
  change (if (parse [49] bitSize).2 != 0 then _ else _) = _
  rw [parsed]
  rfl

end GoLean.Fmt
