import GoLean.Go.Types.BasicPredicates
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.BasicPredicates

private def view (mode : Nat) (bits : BitVec 8) : View :=
  match mode with
  | 0 => ⟨some bits, .basic, 0, .basic bits⟩
  | 1 => ⟨none, .named, 0, .basic bits⟩
  | 2 => ⟨none, .basic, 0, .basic bits⟩
  | 3 => ⟨none, .other, 0, .other⟩
  | 4 => ⟨none, .other, 0, .panics⟩
  | 5 => ⟨none, .basic, 0, .other⟩
  | 6 => ⟨some 0, .basic, 1, .basic 0⟩
  | 7 => ⟨none, .basic, 1, .basic 0⟩
  | 8 | 9 => ⟨none, .parameter, 0, .interface⟩
  | 10 | 12 => ⟨none, .other, 0, .interface⟩
  | 11 => ⟨none, .named, 0, .interface⟩
  | _ => ⟨none, .parameter, 0, .panics⟩

private def flag : Option Bool → String
  | none => "panic"
  | some b => toString b

def main : IO Unit := runTuple fun row => do
  let [mode, flags, mask] := row | throw (IO.userError "invalid basic-predicate fixture")
  let t := view mode.toNat (← wordInput 8 flags)
  let m ← wordInput 8 mask
  return String.intercalate "|" (
    [isValid t, hasName t, isTypeLit t, isTyped t, isUntyped t, isUntypedNumeric t, isTypeParam t].map toString ++
    [isInterface t, isNonTypeParamInterface t, isBasic t m, isBoolean t, isInteger t, isUnsigned t,
     isFloat t, isComplex t, isNumeric t, isString t, isIntegerOrFloat t, isConstType t].map flag)
