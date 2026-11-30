import GoLean.Compress.Flate.HuffmanDecoding
import GoLean.Compress.Flate.CodegenHeader

namespace GoLean.Compress.Flate.HuffmanHeader

open HuffmanDecoding

def ensureBits (count : Nat) (input : Buffer) : Read :=
  (List.range ((count+7)/8+1)).foldl (fun result _ =>
    if result.result != 0 || result.state.width ≥ count then result
    else moreBits result.state) ⟨input,0,0⟩

def takeBits (count : Nat) (input : Buffer) : Read :=
  let next := ensureBits count input
  if next.result != 0 then next
  else
    let b := next.state
    ⟨{ b with bits := b.bits >>> count, width := b.width-count },0,b.bits.toNat % 2^count⟩

structure State where
  input : Buffer
  lengths : Array Nat
  codeLengths : Array Nat
  literal : Decoder
  distance : Decoder

structure Result where
  state : State
  error : Nat := 0

private def readCodeLengths (s : State) (count : Nat) : Result :=
  (codegenOrder.zipIdx).foldl (fun result (position,index) =>
    if result.error != 0 then result
    else
      let s := result.state
      if index ≥ count then ⟨{ s with codeLengths := s.codeLengths.set! position 0 },0⟩
      else
        let next := takeBits 3 s.input
        let s := { s with input := next.state }
        if next.result != 0 then ⟨s,next.result⟩
        else ⟨{ s with codeLengths := s.codeLengths.set! position next.symbol },0⟩) ⟨s,0⟩

private def copyLength (table : Array Nat) (start count length : Nat) : Array Nat :=
  (List.range count).foldl (fun table index => table.set! (start+index) length) table

private def codeLengthsLoop (count : Nat) : Nat → State → Nat → Result
  | 0, s, _ => ⟨s,3⟩
  | fuel+1, s, i =>
    if i ≥ count then ⟨s,0⟩
    else
      let value := huffSym s.literal s.input
      let s := { s with input := value.state }
      if value.result != 0 then ⟨s,value.result⟩
      else if value.symbol < 16 then
        codeLengthsLoop count fuel { s with lengths := s.lengths.set! i value.symbol } (i+1)
      else if value.symbol > 18 then ⟨s,5⟩
      else if value.symbol == 16 && i == 0 then ⟨s,3⟩
      else
        let repeatBase := if value.symbol == 18 then 11 else 3
        let width := if value.symbol == 16 then 2 else if value.symbol == 17 then 3 else 7
        let repeated := if value.symbol == 16 then s.lengths[i-1]! else 0
        let extra := takeBits width s.input
        let s := { s with input := extra.state }
        if extra.result != 0 then ⟨s,extra.result⟩
        else
          let span := repeatBase + extra.symbol
          if i+span > count then ⟨s,3⟩
          else
            let next := { s with lengths := copyLength s.lengths i span repeated }
            codeLengthsLoop count fuel next (i+span)

private def decodeTables (s : State) (literalCount distanceCount : Nat) : Result :=
  let (okay,literal) := init s.literal (s.lengths.toList.take literalCount)
  let s := { s with literal }
  if !okay then ⟨s,3⟩
  else
    let (okay,distance) := init s.distance ((s.lengths.toList.drop literalCount).take distanceCount)
    let s := { s with distance }
    if !okay then ⟨s,3⟩
    else ⟨{ s with literal := { s.literal with minimum := max s.literal.minimum s.lengths[256]! } },0⟩

private def decodeLengths (s : State) (literalCount distanceCount : Nat) : Result :=
  let (okay,table) := init s.literal s.codeLengths.toList
  let s := { s with literal := table }
  if !okay then ⟨s,3⟩
  else
    let lengths := codeLengthsLoop (literalCount+distanceCount) (literalCount+distanceCount+1) s 0
    if lengths.error != 0 then lengths else decodeTables lengths.state literalCount distanceCount

/-- Go 1.27.0 compress/flate/inflate.go:367. All consumed bits, cache
writes and pending input are retained on every error path. -/
def readHuffman (s : State) : Result :=
  let available := ensureBits 14 s.input
  let s := { s with input := available.state }
  if available.result != 0 then ⟨s,available.result⟩
  else
    let literalCount := s.input.bits.toNat % 32 + 257
    if literalCount > 286 then ⟨s,3⟩
    else
      let s := { s with input := { s.input with bits := s.input.bits >>> 5 } }
      let distanceCount := s.input.bits.toNat % 32 + 1
      if distanceCount > 30 then ⟨s,3⟩
      else
        let codeCount := s.input.bits.toNat / 32 % 16 + 4
        let s := { s with input := { s.input with bits := s.input.bits >>> 9, width := s.input.width-14 } }
        let coded := readCodeLengths s codeCount
        if coded.error != 0 then coded else decodeLengths coded.state literalCount distanceCount

theorem readHuffman_noPendingEOF (lengths codes : Array Nat) (literal distance : Decoder) :
    (readHuffman ⟨⟨0,0,0,[],.eof,0,0⟩,lengths,codes,literal,distance⟩).error = 1 := rfl

end GoLean.Compress.Flate.HuffmanHeader
