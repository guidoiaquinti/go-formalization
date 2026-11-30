import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PutStreamingEncoder

def main : IO Unit := runTuple fun row => do
  let [entry, writer, output, scratch] := row | throw (IO.userError "expected entry, writer, output and scratch")
  let header := fun (n : Int) => if n < 0 then none else some n.toNat
  let showHeader := fun (n : Option Nat) => (n.map Int.ofNat).getD (-1)
  let encoder := if writer < 0 then none
    else some (writer == 2 || writer == 3, header output, header scratch)
  let put := if entry == 0 then GoLean.Encoding.Json.putStreamingEncoder
    else GoLean.Encoding.Json.exportPutStreamingEncoder
  return match put encoder with
    | .error _ => "panic"
    | .ok s =>
      s!"{s.bytesBufferPool} {showHeader s.outputCapacity} {showHeader s.scratchCapacity} {s.writerPresent}"
