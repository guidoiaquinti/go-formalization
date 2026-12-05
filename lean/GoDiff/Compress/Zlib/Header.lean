import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Zlib.Header

open GoLean.Compress.Zlib

private def render (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let level :: dict :: prior :: failAt :: bytes := row
    | throw (IO.userError "expected level, dictionary flag, reuse flag, failure index and bytes")
  let dictionary := if dict == 0 then none else some (bytes.map (fun b => UInt8.ofNat b.toNat))
  let result := writeHeader level dictionary [1,2,3,4] (prior != 0) (prior != 0)
    (fun index _ => Int.ofNat index == failAt)
  return String.intercalate " / "
    ([s!"{result.failed} {result.compressor} {result.digest} {result.wroteHeader} {render result.scratch}"] ++ result.calls.map render)
