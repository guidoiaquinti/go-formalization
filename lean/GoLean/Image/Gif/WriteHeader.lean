import GoLean.Image.Gif.BlockWriter
import GoLean.Image.Gif.ColorTable

namespace GoLean.Image.Gif

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def le16 (x : Int) : List Nat :=
  [(x % 256).toNat, ((x / 256) % 256).toNat]

structure HeaderInfo where
  width : Int
  height : Int
  background : Nat
  frames : Nat
  loopCount : Int
  palette : List PaletteColor

structure HeaderResult where
  writer : BlockWriter
  globalCount : Nat := 0
  paletteError : String := "ok"

private def writeLoop (header : HeaderInfo) (writer : BlockWriter) : BlockWriter :=
  if header.frames > 1 && header.loopCount ≥ 0 then
    let writer := encoderWrite writer [33, 255, 11]
    -- The application identifier is written directly even after an earlier error.
    let next := encoderWrite {writer with err := false} (ascii "NETSCAPE2.0")
    let next := {next with err := writer.err || next.err}
    encoderWrite next ([3, 1] ++ le16 header.loopCount ++ [0])
  else writer

/-- Go 1.27.0, src/image/gif/writer.go:136–189.
The sink uses the all-or-error semantics of the sub-block writer model. -/
def writeHeader (header : HeaderInfo) (writer : BlockWriter) : HeaderResult :=
  let writer := encoderWrite writer (ascii "GIF89a")
  if writer.err then ⟨writer, 0, "ok"⟩
  else
    let writer := encoderWrite writer (le16 header.width ++ le16 header.height)
    if header.palette.isEmpty then
      ⟨writeLoop header (encoderWrite writer [0, 0, 0]), 0, "ok"⟩
    else
      let exponent := log2 (Int.ofNat header.palette.length)
      let writer := encoderWrite writer [128 ||| exponent, header.background, 0]
      let (status, count, bytes) := encodeColorTable (List.replicate 768 0) header.palette exponent
      if status != "ok" && !writer.err then ⟨writer, count, status⟩
      else ⟨writeLoop header (encoderWrite writer (bytes.take count)), count, "ok"⟩

theorem writeHeader_existingError (header : HeaderInfo) (writer : BlockWriter)
    (failed : writer.err = true) : writeHeader header writer = ⟨writer, 0, "ok"⟩ := by
  simp [writeHeader, encoderWrite_sticky writer _ failed, failed]

end GoLean.Image.Gif
