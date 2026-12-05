import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:103–117. The buffer is projected to visible bytes. -/
def bufferWrite (dst data : List Nat) : List Nat := dst ++ data
def bufferWriteString (dst text : List Nat) : List Nat := dst ++ text
def bufferWriteByte (dst : List Nat) (byte : Nat) : List Nat := dst ++ [byte]
def bufferWriteRune (dst : List Nat) (rune : Int) : List Nat :=
  GoLean.Unicode.Utf8.appendRune dst rune

/-- Go 1.27.0 fmt/print.go:198–208. Report the appended length in bytes. -/
def ppWrite (dst data : List Nat) : List Nat × Nat × Option String :=
  (bufferWrite dst data, data.length, none)

def ppWriteString (dst text : List Nat) : List Nat × Nat × Option String :=
  (bufferWriteString dst text, text.length, none)

theorem bufferWrite_suffix (dst data : List Nat) :
    (bufferWrite dst data).drop dst.length = data := by
  simp [bufferWrite]

theorem bufferWriteString_suffix (dst data : List Nat) :
    (bufferWriteString dst data).drop dst.length = data := by
  simp [bufferWriteString]

theorem bufferWriteByte_suffix (dst : List Nat) (byte : Nat) :
    (bufferWriteByte dst byte).drop dst.length = [byte] := by
  simp [bufferWriteByte]

theorem bufferWriteRune_suffix (dst : List Nat) (rune : Int) :
    (bufferWriteRune dst rune).drop dst.length =
      GoLean.Unicode.Utf8.appendRune [] rune := by
  simp [bufferWriteRune, GoLean.Unicode.Utf8.appendRune]

theorem ppWrite_count (dst data : List Nat) :
    (ppWrite dst data).2 = (data.length, none) := rfl

theorem ppWriteString_count (dst data : List Nat) :
    (ppWriteString dst data).2 = (data.length, none) := rfl

end GoLean.Fmt
