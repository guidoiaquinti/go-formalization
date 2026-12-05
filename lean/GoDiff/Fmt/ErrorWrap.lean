import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ErrorWrap

open GoLean.Fmt

private def childText (c : Option Nat) : String := (c.map toString).getD "-"
private def childrenText (c : Option (List (Option Nat))) : String :=
  (c.map (fun xs => String.intercalate "," (xs.map childText))).getD "nil"

def main : IO Unit := runTuple fun row => do
  let seed :: mask :: slice :: indices := row.map Int.toNat
    | throw (IO.userError "expected error wrapping case")
  let message := s!"case {seed}"
  let children := if slice == 0 then none
                  else if slice == 1 then some []
                  else some [none,some 0,some 1]
  let single : WrappedError := ⟨message, if mask.testBit 0 then some 0 else none⟩
  let multiple : WrappedErrors := ⟨message,children⟩
  let direct := s!"{wrapErrorError single}:{childText (wrapErrorUnwrap single)}:{wrapErrorsError multiple}:{childrenText (wrapErrorsUnwrap multiple)}"
  let operands := (List.range 3).map (fun i => if mask.testBit i then some i else none)
  let formatted := message ++ String.join (indices.map fun i =>
    if mask.testBit i then s!"/err{i}" else s!"/%!w(int={i})")
  let describe := fun result => match result with
    | ErrorResult.plain m => s!"{m}:plain"
    | .single e => s!"{e.message}:single:{childText e.child}"
    | .multiple e => s!"{e.message}:multiple:{childrenText e.children}"
  let result := describe (errorf formatted indices true operands)
  let original := message ++ String.join (indices.map fun i => s!"/%[{i+1}]w")
  let actualOperands := if indices.isEmpty then [] else operands
  let directCall := (privateErrorf original formatted indices true actualOperands).map describe
  let escaped := (privateErrorf (message ++ "/%%") (message ++ "/%") [] false []).map describe
  let extra := (privateErrorf message (message ++ "%!(EXTRA int=1)") [] false [none]).map describe
  return String.intercalate "|" [direct, result, directCall.getD "nil", escaped.getD "nil", extra.getD "nil"]
