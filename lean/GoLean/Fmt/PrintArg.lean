import GoLean.Fmt.BoolDispatch
import GoLean.Fmt.BytesDispatch
import GoLean.Fmt.FloatFormat
import GoLean.Fmt.PointerFormat

namespace GoLean.Fmt

inductive PrintArgValue where
  | absent
  | boolean (value : Bool)
  | integer (bits : UInt64) (signed : Bool)
  | float (bits : BitVec 64) (size : Int)
  | complex (real imag : BitVec 64) (size : Int)
  | string (value : List Nat)
  | bytes (value : Option (List Nat))
  | pointer (address : UInt64)

private def argBytes (text : String) : List Nat :=
  text.toUTF8.data.toList.map UInt8.toNat

private def printArgValue (value : PrintArgValue) (verb : Char) (sharpV : Bool) : List Nat :=
  let opts : TextOptions := ⟨none, none, false, false⟩
  match value with
  | .absent => if verb == 'v' || verb == 'T' then argBytes "<nil>"
      else (ppBadVerb [] verb.toNat none none).1
  | .boolean b => ppFmtBool opts b verb true
  | .integer bits signed => ppFmtInteger opts verb signed false false false sharpV bits
  | .float bits size => ppFmtFloat opts bits size verb.toNat false false false
  | .complex real imag size => (ppFmtComplex opts real imag size verb.toNat false false false).1
  | .string text => ppFmtString opts verb false false false sharpV text
  | .bytes data => ppFmtBytes opts verb false false false sharpV data "[]byte"
  | .pointer addr => ppFmtPointer opts verb false false false sharpV (some addr) "*int" []

/-- Go 1.27.0 fmt/print.go:674–752. The type name and reflected dispatch
are projected to the sampled concrete values. -/
def ppPrintArg (value : PrintArgValue) (typeName : String) (verb : Char) (sharpV : Bool) : List Nat :=
  match value with
  | .absent => printArgValue value verb sharpV
  | _ =>
    if verb == 'T' then argBytes typeName
    else if verb == 'p' then
      match value with
      | .bytes _ => ppFmtPointer ⟨none,none,false,false⟩ verb false false false false (some 0) typeName []
      | .pointer _ => printArgValue value verb sharpV
      | _ => (ppBadVerb [] 112 (some (typeName, printArgValue value 'v' false)) none).1
    else printArgValue value verb sharpV

theorem ppPrintArg_nil_type (name : String) (sharpV : Bool) :
    ppPrintArg .absent name 'T' sharpV = argBytes "<nil>" := rfl

end GoLean.Fmt
