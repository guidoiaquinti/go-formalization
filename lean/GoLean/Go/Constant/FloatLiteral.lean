import GoLean.Go.Constant.Make
import GoLean.Math.Big.FloatParse
import GoLean.Math.Big.IntParse

namespace GoLean.Go.Constant

open GoLean.Math.Big
open GoLean.Math.Big.FloatState (State)

inductive FloatLiteralResult where
  | rational (terms : FractionTerms)
  | floating (value : State)
  | unknown
  | absent

/-- Go 1.27.0 src/go/constant/value.go:326–343. Limits exclude literals whose
    exponent scaling can overflow Float or exceed the Rat.SetString limits. -/
def makeFloatFromLiteral (bytes : List Nat) : FloatLiteralResult :=
  match FloatParse.setString bytes 512 0 with
  | none => .absent
  | some value =>
    match value.magnitude with
    | .zero => .rational ⟨0, 1⟩
    | .infinity => .unknown
    | .finite sig exp =>
      if smallFloatExponent (Int.ofNat (sig.log2 + 1) + exp) then
        match FloatParse.scannedFiniteTerms bytes with
        | some (n, d) => .rational (normalizedFraction n d)
        | none => .floating value
      else .floating value

theorem makeFloatFromLiteral_invalid : makeFloatFromLiteral [33] = .absent := rfl

theorem makeFloatFromLiteral_signedZero : makeFloatFromLiteral [45,48] = .rational ⟨0, 1⟩ := rfl

inductive LiteralToken where
  | integer | floating | imaginary
  | character (unquoted : Option Nat)
  | string (unquoted : Option (List Nat))
  | invalid (display : String)

inductive LiteralValue where
  | unknown
  | integer (value : IntegerValue)
  | floating (value : FloatLiteralResult)
  | imaginary (value : FloatLiteralResult)
  | string (bytes : List Nat)

private def floatAsLiteral (imaginary : Bool) : FloatLiteralResult → LiteralValue
  | .absent | .unknown => .unknown
  | value => if imaginary then .imaginary value else .floating value

/-- Go 1.27.0 src/go/constant/value.go:425–463. Character and string
    unquoting are delegated. A character outcome observes UnquoteChar on
    the interior bytes, including its acceptance of trailing bytes. -/
def makeFromLiteral (lit : List Nat) (token : LiteralToken) (reserved : Nat) :
    Except String LiteralValue :=
  if reserved != 0 then .error "MakeFromLiteral called with non-zero last argument"
  else match token with
    | .integer => .ok (match IntParse.setString 0 lit with
        | some integer => .integer (makeInt integer)
        | none => .unknown)
    | .floating => .ok (floatAsLiteral false (makeFloatFromLiteral lit))
    | .imaginary => .ok (match lit.reverse with
        | 105 :: reversed => floatAsLiteral true (makeFloatFromLiteral reversed.reverse)
        | _ => .unknown)
    | .character unquoted => .ok (if lit.length < 2 then .unknown else
        match unquoted with
        | none => .unknown
        | some c => .integer (.small (BitVec.ofNat 64 c)))
    | .string unquoted => .ok (match unquoted with
        | none => .unknown
        | some bytes => .string bytes)
    | .invalid display => .error (display ++ " is not a valid token")

theorem makeFromLiteral_imaginaryEmpty :
    makeFromLiteral [] .imaginary 0 = .ok .unknown := rfl

theorem makeFromLiteral_nonzero (lit : List Nat) (token : LiteralToken) :
    makeFromLiteral lit token 1 = .error "MakeFromLiteral called with non-zero last argument" := rfl

end GoLean.Go.Constant
