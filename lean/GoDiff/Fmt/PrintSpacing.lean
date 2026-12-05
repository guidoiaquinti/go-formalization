import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.PrintSpacing

open GoLean.Fmt

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def arguments : List Int → List SpacedArgument
  | kind :: value :: rest =>
    let arg : SpacedArgument := match kind.toNat with
      | 0 => ⟨true, []⟩
      | 1 => ⟨true, [255, 0]⟩
      | 2 => ⟨true, bytes "界"⟩
      | 3 => ⟨false, bytes (toString value)⟩
      | 4 => ⟨false, bytes (toString (value != 0))⟩
      | 5 => ⟨false, bytes "<nil>"⟩
      | _ => ⟨false, bytes "method"⟩
    arg :: arguments rest
  | _ => []

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let _marker :: values := row
    | throw (IO.userError "expected fmt print spacing input")
  let args := arguments values
  let base := [ppDoPrint [58] args, ppDoPrintln [58] args, sprint args, sprintln args,
    appendPrint [255, 0] args, appendPrintln [255, 0] args].map hex
  let writers : List (List Nat → Nat × Nat) :=
    [fun bytes => (bytes.length, 0), fun bytes => (bytes.length/2, 1),
     fun bytes => (bytes.length/2, 0), fun _ => (0, 1)]
  let calls := writers.flatMap fun write => [fprint write args, fprintln write args]
  let snapshots := calls.map fun (bytes, count, err) =>
    String.intercalate "," [hex bytes, toString count, toString err, "1"]
  let successful := fun data : List Nat => (data.length, 0)
  let closed := fun _ : List Nat => (0, 1)
  let stdoutCalls := [printStdout successful args, printlnStdout successful args,
    printStdout closed args, printlnStdout closed args]
  let stdoutRows := stdoutCalls.map fun (bytes, count, err) =>
    String.intercalate "," [hex (bytes.take count), toString count, toString err]
  return String.intercalate "|" (base ++ snapshots ++ stdoutRows)
