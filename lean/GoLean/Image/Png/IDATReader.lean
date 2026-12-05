import GoLean.Image.Png.Chunk

namespace GoLean.Image.Png

structure IDATReader where
  input : List Nat
  remaining : Nat
  crc : Nat

private def word (bytes : List Nat) : Nat := bytes.foldl (fun x b => 256 * x + b) 0

private def update (crc : Nat) (bytes : List Nat) : Nat :=
  let word := GoLean.Hash.CRC32.simpleUpdate (UInt32.ofNat crc)
    (some (GoLean.Hash.CRC32.simpleMakeTable 0xedb88320)) (bytes.map UInt8.ofNat)
  (word.getD 0).toNat

private def advanceChunk (state : IDATReader) : Nat → String × IDATReader
  | 0 => ("short", state)
  | fuel + 1 =>
    if state.remaining != 0 then ("ok", state)
    else
      let (status, used) := verifyChecksum state.crc state.input
      let state := {state with input := state.input.drop used}
      if status != "ok" then (status, state)
      else if state.input.length < 8 then
        (if state.input.isEmpty then "EOF" else "short", {state with input := []})
      else
        let header := state.input.take 8
        let tag := header.drop 4
        let next := {state with input := state.input.drop 8, remaining := word (header.take 4)}
        if tag != [73,68,65,84] then ("not enough", next)
        else advanceChunk {next with crc := chunkCRC tag} fuel

/-- Go 1.27.0, src/image/png/reader.go:332–361.
One successful Read is bounded by the current IDAT payload. The underlying
finite reader behaves like bytes.Reader. -/
def decoderRead (nativeWidth count : Nat) (state : IDATReader) :
    List Nat × String × IDATReader :=
  if count == 0 then ([], "ok", state)
  else
    let (status, next) := advanceChunk state (state.input.length + 1)
    if status != "ok" then ([], status, next)
    else if (BitVec.ofNat nativeWidth next.remaining).toInt < 0 then ([], "overflow", next)
    else
      let bytes := next.input.take (min count next.remaining)
      let final := { next with
        input := next.input.drop bytes.length
        remaining := next.remaining - bytes.length
        crc := update next.crc bytes }
      (bytes, if bytes.isEmpty then "EOF" else "ok", final)

theorem decoderRead_emptyDestination (width : Nat) (state : IDATReader) :
    decoderRead width 0 state = ([], "ok", state) := rfl

end GoLean.Image.Png
