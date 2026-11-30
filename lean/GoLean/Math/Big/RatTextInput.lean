import GoLean.Math.Big.RatParse
import GoLean.Net.Url.ErrorMethods

namespace GoLean.Math.Big.RatTextInput

open RatParse (Fraction setStringReceiver)

inductive Result where
  | success (value : Fraction)
  | failure (message : List Nat)
  | panic
deriving Repr, DecidableEq

private def ascii (text : String) : List Nat :=
  text.toList.map Char.toNat

private def parse (receiver : Bool) (text : List Nat) (syntaxError : Unit → List Nat) : Result :=
  match setStringReceiver receiver text with
  | .error _ => .panic
  | .ok none => .failure (syntaxError ())
  | .ok (some value) => .success value

def scan (receiver : Bool) (verb : Int) (token : Except (List Nat) (List Nat)) : Result :=
  match token with
  | .error err => .failure err
  | .ok bytes =>
    if [101,102,103,69,70,71,118].contains verb then
      parse receiver bytes (fun _ => ascii "Rat.Scan: invalid syntax")
    else .failure (ascii "Rat.Scan: invalid verb")

def unmarshalText (receiver : Bool) (text : List Nat) : Result :=
  parse receiver text (fun _ =>
    ascii "math/big: cannot unmarshal " ++ GoLean.Net.Url.quoteGoString text ++ ascii " into a *big.Rat")

theorem scan_tokenError (receiver : Bool) (verb : Int) (err : List Nat) :
    scan receiver verb (.error err) = .failure err := rfl

theorem unmarshalText_ratio :
    unmarshalText true [49,47,50] = .success ⟨1,2⟩ := rfl

end GoLean.Math.Big.RatTextInput
