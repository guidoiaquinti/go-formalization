import GoLean.Internal.Strconv.FloatRead

namespace GoLean.Internal.Strconv.ComplexRead

open FloatRead (Error Parsed parseFloatPrefix)

structure Value where
  real : Nat := 0
  imaginary : Nat := 0
  error : Error := .ok
  deriving DecidableEq

private def syntaxError : Value := ⟨0,0,.syntax⟩

private def parentheses (input : List Nat) : List Nat :=
  if input.length ≥ 2 && input.head? == some 40 && input.getLast? == some 41 then
    input.dropLast.drop 1
  else input

/-- Go 1.27.0 internal/strconv/atoc.go:37–94. -/
def parseComplex (input : List Nat) (width : Int) : Value :=
  let size := if width == 64 then 32 else 64
  let body := parentheses input
  let first := parseFloatPrefix body size
  if first.error == .syntax then syntaxError
  else
    let tail := body.drop first.consumed
    match tail with
    | [] => ⟨first.bits,0,first.error⟩
    | [105] => ⟨0,first.bits,first.error⟩
    | b :: rest =>
      if b != 43 && b != 45 then syntaxError
      else
        let next := if b == 43 && !rest.isEmpty && rest.head? != some 43 then rest else tail
        let second := parseFloatPrefix next size
        if second.error == .syntax || next.drop second.consumed != [105] then syntaxError
        else ⟨first.bits, second.bits, if first.error == .range || second.error == .range then .range else .ok⟩

/-- Go 1.27.0 strconv/number.go:58–64. -/
def publicParseComplex (input : List Nat) (width : Int) : Value × Option (List Nat) :=
  let value := parseComplex input width
  (value, if value.error == .ok then none else some input)

theorem parseComplex_empty : parseComplex [] 128 = ⟨0,0,.syntax⟩ := rfl

theorem publicParseComplex_empty :
    publicParseComplex [] 128 = (⟨0,0,.syntax⟩,some []) := rfl

end GoLean.Internal.Strconv.ComplexRead
