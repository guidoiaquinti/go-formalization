import GoLean.Compress.Flate.CompressorStream
import GoDiff.Compress.Flate.BlockReport
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.CompressorStream
open GoLean.Compress.Flate.BlockWriter (Bytes)
open GoDiff.Compress.Flate.BlockReport

private def state (d : Compressor) (view : Nat) : String :=
  s!"{d.window.size}:{d.windowEnd}:{d.sync}:{d.error}:{d.writer.core.sink == 128}:" ++
    s!"{digestWords (d.window.extract 0 view).toList}|" ++ receipt d.writer

private def makeWindow (d : Compressor) (n salt pattern : Nat) : Compressor :=
  let n := min n d.window.size
  let window := (List.range n).foldl (fun v i => v.set! i (byteAt salt pattern i)) d.window
  { d with window,windowEnd := n }

private def notify (n error : Nat) : String := s!"{n}:{error}"

private def trace (d : Compressor) (data : Bytes) (publicAPI : Bool) (style : Nat) :
    Compressor × List String :=
  let put := if publicAPI then writerWrite else write
  let sync := if publicAPI then writerFlush else syncFlush
  let endStream := if publicAPI then writerClose else close
  let (d,n,err) := put d data
  let steps := [notify n err]
  let (d,steps) :=
    if style%2 == 0 then
      let (d,err) := sync d
      (d,steps ++ [notify 0 err])
    else (d,steps)
  let (d,n,err) := put d (data.extract 0 (min 3 data.size))
  let (d,err₂) := sync d
  let (d,err₃) := endStream d
  let (d,err₄) := endStream d
  let (d,n₂,err₅) := put d #[65]
  (d,steps ++ [notify n err,notify 0 err₂,notify 0 err₃,notify 0 err₄,notify n₂ err₅])

def main : IO Unit := runTuple fun row => do
  let [op,mode,sink,committed,sticky,capacity,before,size,seed,style] := row |
    throw (IO.userError "expected compressor stream fixture")
  let d := fresh (mode != 0) sink.toNat
  let window := if op == 0 then Array.replicate capacity.toNat 0 else d.window
  let d := makeWindow { d with window } before.toNat (seed.toNat+5) (style.toNat%4)
  let d := { d with
    error := sticky.toNat
    sync := style.toNat &&& 4 != 0
    writer := { d.writer with core := { d.writer.core with error := committed.toNat } } }
  let data := (Array.range size.toNat).map (byteAt seed.toNat (style.toNat%4))
  let view := min d.window.size (before.toNat+size.toNat+3)
  let (d,out) :=
    match op with
    | 0 =>
      let (n,d) := fillBlock d data
      (d,[notify n 0])
    | 1 =>
      let (d,err) := writeStoredBlock d data
      (d,[notify 0 err])
    | 2 => (store d,[])
    | 3 => (deflateHuff d,[])
    | _ => trace d data (op == 5) style.toNat
  return String.intercalate "|" out ++ "|" ++ state d view
