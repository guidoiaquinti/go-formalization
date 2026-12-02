import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.SemanticErrorWithPosition

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [scenario, code] := row | throw (IO.userError "expected scenario and cause")
  let stack := (TokenStack.appendLiteral (TokenStack.pushArray {}).2).2
  let progressed := scenario >= 2
  let state := if progressed then (TokenStack.appendLiteral stack).2 else stack
  let prior : SemanticPosition := if code == 3 then ⟨"preserved", "string", 99, [47, 120]⟩ else {}
  let (result, cause) := newSemanticErrorWithPosition (scenario == 0) ⟨state, {}, {}⟩
    (2, 1) (if progressed then 11 else 5) (if scenario == 0 then 1 else 2)
    (if scenario == 3 then 0 else 4) "bool" prior
    (if code == 1 then .wrappedEOF else .directEOF)
  let label := if cause == .unexpectedEOF then "unexpected" else "wrapped"
  return s!"{result.action}|{result.goType}|{result.offset}|{String.ofList (result.pointer.map Char.ofNat)}|{label}"
