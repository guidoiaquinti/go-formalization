import GoDiff.Math.Bits.Tuple
import GoLean.Mime.QuotedPrintable.Read

open GoLean.Mime.QuotedPrintable

private def callback (terminal : Nat) (source : List (BitVec 8)) :
    List (BitVec 8) × Nat × List (BitVec 8) :=
  let next := source.take 4096
  match next.findIdx? (· == 10) with
  | some index => (next.take (index+1),0,source.drop (index+1))
  | none => if next.length == 4096 then (next,3,source.drop 4096) else (source,terminal,[])

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let terminal :: capacity :: bytes := row
    | throw (IO.userError "expected terminal error, capacity and source")
  let bytes ← bytes.mapM (wordInput 8)
  let budget := bytes.length*2+4
  let mut source := bytes
  let mut state := newReader
  let mut rows := []
  for size in [capacity.toNat, 0, capacity.toNat+1, capacity.toNat, capacity.toNat+2] do
    let (next,rest,output,error) := readerRead (callback terminal.toNat) budget state source size
    state := next
    source := rest
    let destination := output ++ List.replicate (size-output.length) 165
    rows := rows ++ [s!"{output.length} {error} {state.readError} {render state.line} / {render destination}"]
  return String.intercalate " | " rows
