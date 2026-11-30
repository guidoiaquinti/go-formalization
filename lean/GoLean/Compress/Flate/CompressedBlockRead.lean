import GoLean.Compress.Flate.DictionaryCopy
import GoLean.Compress.Flate.HuffmanHeader
import GoLean.Compress.Flate.StoredBlockRead
import GoLean.Compress.Flate.TokenWriter

namespace GoLean.Compress.Flate.CompressedBlockRead

open HuffmanDecoding (Decoder Buffer Read init fixedLengths huffSym)
open HuffmanHeader (ensureBits takeBits readHuffman)
open StoredBlockRead (Bytes)

structure Reader where
  tables : HuffmanHeader.State
  window : DictionaryState
  chunk : Nat
  header : Bytes
  output : Bytes
  final : Bool
  step : Nat
  stepState : Nat
  active : Nat
  copyLen : Nat
  copyDist : Nat

private def input (r : Reader) : Buffer := r.tables.input

private def put (r : Reader) (b : Buffer) : Reader :=
  { r with tables := { r.tables with input := b } }

private def failed (r : Reader) (status : Nat) : Reader :=
  put r { input r with stored := status }

private def storedError : Nat → Nat
  | 1 => 2
  | 2 => 3
  | 3 => 4
  | 4 => 6
  | 5 => 1
  | _ => 0

private def compressedError : Nat → Nat
  | 2 => 1
  | 3 => 2
  | 4 => 3
  | 6 => 4
  | 1 => 5
  | _ => 0

private def adapt (r : Reader) (f : StoredBlockRead.Reader → StoredBlockRead.Reader) : Reader :=
  let b := input r
  let readTerminal := match b.failure with | .eof => 1 | _ => 3
  let source : StoredBlockRead.Source :=
    ⟨b.pending.map (BitVec.ofNat 8),r.chunk,readTerminal,false,b.attempts⟩
  let bridge : StoredBlockRead.Reader :=
    ⟨source,r.window,b.offset,b.bits.toNat,b.width,r.header,r.final,storedError b.stored,r.output,r.step,r.copyLen,0⟩
  let changed := f bridge
  let bits : Buffer := ⟨BitVec.ofNat 32 changed.word,changed.width,changed.offset,
    changed.source.pending.map BitVec.toNat,b.failure,compressedError changed.error,changed.source.calls⟩
  { put r bits with window := changed.window, header := changed.header, output := changed.output,
                    step := changed.step, copyLen := changed.copyLen }

private def flush (r : Reader) (resume : Nat) : Reader :=
  let (bytes,window) := readFlush r.window
  { r with window,output := bytes.bytes,step := 4,stepState := resume }

def fixed : Decoder := (init {} fixedLengths).2

private def readLength (r : Reader) (symbol : Nat) : Reader × Read :=
  let code := symbol-257
  let width := if code < 8 || code == 28 then 0 else code/4-1
  let extra := takeBits width (input r)
  let length := TokenWriter.lengthBases[code]! + 3 + extra.symbol
  (put r extra.state,{ extra with symbol := length })

private def distanceSymbol (r : Reader) : Read :=
  if r.active == 1 then
    let value := takeBits 5 (input r)
    { value with symbol := (reverseBits (BitVec.ofNat 16 value.symbol) 5).toNat }
  else huffSym r.tables.distance (input r)

private def readDistance (r : Reader) : Read :=
  let value := distanceSymbol r
  if value.result != 0 then value
  else if value.symbol < 4 then { value with symbol := value.symbol+1 }
  else if value.symbol ≥ 30 then { value with result := 3 }
  else
    let width := (value.symbol-2)/2
    let extra := takeBits width value.state
    let base := (2+value.symbol%2)*2^width+1
    { extra with symbol := base+extra.symbol }

private def readBlock : Nat → Reader → Bool → Reader
  | 0, r, _ => r
  | fuel+1, r, copying =>
    if copying then
      let direct := tryWriteCopy r.window r.copyDist r.copyLen
      let (count,window) := if direct.1 == 0 then writeCopy r.window r.copyDist r.copyLen else direct
      let r := { r with window, copyLen := r.copyLen-count }
      if availWrite window == 0 || r.copyLen > 0 then flush r 1
      else readBlock fuel r false
    else
      let value := huffSym (if r.active == 1 then fixed else r.tables.literal) (input r)
      let r := put r value.state
      if value.result != 0 then failed r value.result
      else if value.symbol < 256 then
        let window := (writeByte r.window (BitVec.ofNat 8 value.symbol)).getD r.window
        let r := { r with window }
        if availWrite window == 0 then flush r 0 else readBlock fuel r false
      else if value.symbol == 256 then adapt r StoredBlockRead.finishBlock
      else if value.symbol ≥ 286 then failed r 3
      else
        let (r,length) := readLength r value.symbol
        if length.result != 0 then failed r length.result
        else
          let distance := readDistance r
          let r := put r distance.state
          if distance.result != 0 then failed r distance.result
          else if distance.symbol > histSize r.window then failed r 3
          else readBlock fuel { r with copyLen := length.symbol, copyDist := distance.symbol } true

/-- Go 1.27.0 compress/flate/inflate.go:479; resumes history copying
or reads literals and matches until a flush, end marker, or input error. -/
def huffmanBlock (r : Reader) : Reader :=
  readBlock (2 * (8*(input r).pending.length + (input r).width) + 16) r (r.stepState == 1)

/-- Go 1.27.0 compress/flate/inflate.go:302. Routes the block type and
preserves the read-to-clear behavior of the initial three bits. -/
def nextBlock (r : Reader) : Reader :=
  let word := takeBits 3 (input r)
  let update := put r word.state
  if word.result != 0 then failed update word.result
  else
    let next := if (input r).width < 3 then failed update 0 else update
    let next := { next with final := word.symbol%2 == 1 }
    match word.symbol/2 with
    | 0 => adapt next StoredBlockRead.dataBlock
    | 1 => huffmanBlock { next with active := 1 }
    | 2 =>
      let result := readHuffman next.tables
      let next := failed { next with tables := result.state } result.error
      if result.error != 0 then next
      else huffmanBlock { next with active := 2 }
    | _ => failed next 3

theorem nextBlock_emptyEOF (r : Reader)
    (h : input r = ⟨0,0,0,[],.eof,0,0⟩) :
    (input (nextBlock r)).stored = 1 := by
  unfold nextBlock
  rw [h]
  rfl

theorem huffmanBlock_emptyTable (r : Reader) (hActive : r.active ≠ 1)
    (hStep : r.stepState ≠ 1) (hEmpty : r.tables.literal = {}) :
    (input (huffmanBlock r)).stored = 3 := by
  simp [huffmanBlock, readBlock, hActive, hStep, hEmpty, HuffmanDecoding.huffSym_empty, failed, put, input]

end GoLean.Compress.Flate.CompressedBlockRead
