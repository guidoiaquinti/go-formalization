import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Text

open GoLean.Regexp

private def renderBytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def renderText (result : Except Unit AppendedText) : String :=
  match result with
  | .error _ => "panic"
  | .ok text => s!"{(text.bytes.map renderBytes).getD "nil"} {if text.reused then 1 else 0}"

def main : IO Unit := runTuple fun row => do
  let mode :: capacity :: length :: expressionLength :: input := row
    | throw (IO.userError "expected regexp, prefix and quoting fixture")
  let contents := input.map Int.toNat
  let expression := contents.take expressionLength.toNat
  let raw := contents.drop expressionLength.toNat
  let stored := if mode = 1 then none
    else if mode = 0 then some [] else some expression
  let cap := if capacity < 0 then none else some capacity.toNat
  let existing := (List.range length.toNat).map fun i => (i + 240) % 256
  let string := match regexpString stored with
    | .error _ => "panic"
    | .ok expr => renderBytes expr
  return s!"{renderBytes (quoteMeta raw)} | {string} | {renderText (regexpAppendText stored ⟨existing, cap⟩)} | {renderText (regexpMarshalText stored)}"
