import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Zlib.WriterState

open GoLean.Compress.Zlib

private def render (result : Except Int WriterState) : String :=
  match result with
  | .error level => s!"err:{level}"
  | .ok state =>
    let dict := state.dictionary.elim "-" (fun bytes => toString bytes.length)
    let digest := state.digest.elim "-" toString
    let scratch := String.intercalate "," (state.scratch.map toString)
    s!"{state.sink} {state.level} {dict} {state.compressor.isSome} {digest} {state.failed} {scratch} {state.wroteHeader}"

def main : IO Unit := runTuple fun row => do
  let [level, dict, initialized] := row
    | throw (IO.userError "expected level, dictionary flag and initialized flag")
  let dictionary := if dict == 0 then none else some (if dict == 1 then [] else [65,66])
  let state : WriterState := ⟨0,6,dictionary,
    if initialized == 0 then none else some 0,
    if initialized == 0 then none else some 99,true,[1,2,3,4],true⟩
  return s!"{render (newWriter 0)} / {render (newWriterLevel 0 level)} / {render (newWriterLevelDict 0 level dictionary)} / {render (.ok (reset state 1))}"
