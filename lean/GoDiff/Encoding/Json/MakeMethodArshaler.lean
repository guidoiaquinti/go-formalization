import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeMethodArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [kind, legacy, forced, input] := row | throw (IO.userError "expected method arshaler fixture")
  let streamed : MarshalMethodResult := match input with
    | 1 => .streamUnsupported false
    | 2 => .streamUnsupported true
    | 3 => .streamSuccess "" false
    | _ => .streamSuccess "\"stream\"" true
  let methods : List MarshalMethod :=
    if kind == 1 then [⟨false, .success "\"text\""⟩, ⟨true, .success "\"append\""⟩]
    else if kind == 4 then []
    else [⟨false, .success "\"json\""⟩, ⟨true, streamed⟩]
  let (nonDefault, result) :=
    makeMethodArshaler (kind == 2 || kind == 3) (legacy == 1) (forced == 1) "\"default\"" methods
  let output := match result with | .ok token => token | .error status => status
  return s!"{nonDefault}|{output}"
