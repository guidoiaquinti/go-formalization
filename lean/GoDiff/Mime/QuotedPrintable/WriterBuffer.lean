import GoDiff.Math.Bits.Tuple
import GoLean.Mime.QuotedPrintable.WriterBuffer

open GoLean.Mime.QuotedPrintable

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map (fun b => toString b.toNat))

private def report (state : WriterState) (failed : Bool) (attempts : List (List (BitVec 8))) : String :=
  String.intercalate " / " ([s!"{failed} {state.cr} {state.binary} {render state.line}"] ++ attempts.map render)

def main : IO Unit := runTuple fun row => do
  let failFlag :: cr :: binary :: byte :: initial := row
    | throw (IO.userError "expected error flag, CR, binary, byte and line")
  let byte ← wordInput 8 byte
  let initial ← initial.mapM (wordInput 8)
  let state : WriterState := ⟨initial, cr != 0, binary != 0⟩
  let write := fun (_ : List (BitVec 8)) => failFlag != 0
  let operations := [flush write state, insertCRLF write state,
    insertSoftLineBreak write state, encode write state byte, checkLastByte write state]
  let (closed,error,attempts) := close write state
  return String.intercalate " | " ([report newWriter false []] ++
    operations.map (fun (state,failed,attempted) => report state failed attempted.toList) ++
    [report closed error attempts])
