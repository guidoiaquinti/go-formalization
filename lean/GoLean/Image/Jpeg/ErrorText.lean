import Init.Data.BitVec.Basic

namespace GoLean.Image.Jpeg

private def bytes (s : String) : List (BitVec 8) :=
  s.toUTF8.data.toList.map UInt8.toBitVec

/-- Go 1.27.0 image/jpeg/reader.go:20. A Go string may contain arbitrary bytes. -/
def formatError (message : List (BitVec 8)) : List (BitVec 8) :=
  bytes "invalid JPEG format: " ++ message

/-- Go 1.27.0 image/jpeg/reader.go:25. The message bytes are preserved verbatim. -/
def unsupportedError (message : List (BitVec 8)) : List (BitVec 8) :=
  bytes "unsupported JPEG feature: " ++ message

theorem formatError_message (message : List (BitVec 8)) :
    (formatError message).drop 21 = message := by
  change (bytes "invalid JPEG format: " ++ message).drop
    (bytes "invalid JPEG format: ").length = message
  simp

theorem unsupportedError_message (message : List (BitVec 8)) :
    (unsupportedError message).drop 26 = message := by
  change (bytes "unsupported JPEG feature: " ++ message).drop
    (bytes "unsupported JPEG feature: ").length = message
  simp

end GoLean.Image.Jpeg
