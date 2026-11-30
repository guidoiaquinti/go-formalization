import GoLean.Compress.Flate.StoredBlockRead
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open GoLean.Compress.Flate.StoredBlockRead

private def nums (xs : List Nat) : String := String.intercalate "," (xs.map toString)
private def bytes (xs : Bytes) : String := nums (xs.map BitVec.toNat)

private def output (r : Reader) : String :=
  let dims := [r.offset,r.word,r.width,if r.final then 1 else 0,r.error,r.step,r.copyLen,r.callbacks,r.source.calls]
  let window := [r.window.read,r.window.written,if r.window.full then 1 else 0]
  String.intercalate ";" [nums dims, nums window,bytes r.header,bytes r.window.backing,bytes r.output,bytes r.source.pending]

private def callbacks : List Nat → List Callback
  | code :: value :: rest => ⟨code,value⟩ :: callbacks rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let size :: rd :: wr :: full :: final :: error :: copy :: chunk :: terminal ::
    last :: cap :: outLen :: inLen :: raw := row.map Int.toNat
    | throw (IO.userError "expected stored-block row")
  let backing := (raw.take size).map (BitVec.ofNat 8)
  let raw := raw.drop size
  let out := (raw.take outLen).map (BitVec.ofNat 8)
  let raw := raw.drop outLen
  let input := (raw.take inLen).map (BitVec.ofNat 8)
  let actions := callbacks (raw.drop inLen)
  let stream : Source := ⟨input,chunk,terminal,last != 0,0⟩
  let dict : DictionaryState := ⟨backing,size,rd,wr,full != 0,true⟩
  let reader : Reader := ⟨stream,dict,17,12345,11,[7,8,9,10],final != 0,error,out,4,copy,0⟩
  let checked := read { reader with step := 3 } cap actions
  let dest := checked.bytes ++ List.replicate (cap-checked.bytes.length) 165
  let readOutput := s!"{checked.bytes.length},{checked.result};{bytes dest};{output checked.state}"
  return String.intercalate "|" [output (dataBlock reader), output (copyData reader), output (finishBlock reader), readOutput]
