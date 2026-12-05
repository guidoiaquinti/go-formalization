import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.WriterStream

open GoLean.Bufio

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (count err : Nat) (state : SmallWriter) : String :=
  let calls := state.calls.map fun (isString, data) =>
    (if isString then "s" else "w") ++ bytes data
  s!"{count} {err} {state.error} {bytes state.data} {String.intercalate "," calls}"

def main : IO Unit := runTuple fun row => do
  let size :: count :: sticky :: stringWriter :: length :: initialEmpty :: terminal ::
      delegate :: delegateCount :: delegateError :: plans := row
    | throw (IO.userError "expected writer stream fixture")
  let s : SmallWriter :=
    ⟨size.toNat, List.range count.toNat, sticky.toNat, plans.map Int.toNat, stringWriter = 1, []⟩
  let input := (List.range length.toNat).map (· + 128)
  let (n, afterWrite) := writerWrite s input
  let (m, afterString) := writerWriteString s input
  let source : ScriptedSource := ⟨input, initialEmpty.toNat, terminal.toNat, []⟩
  let result := writerReadFrom s source (delegate = 1) delegateCount.toNat delegateError.toNat
  return String.intercalate " | " [render n afterWrite.error afterWrite,
    render m afterString.error afterString,
    render result.count result.error result.writer,
    s!"{if result.delegated then 1 else 0} {bytes result.source.requests}"]
