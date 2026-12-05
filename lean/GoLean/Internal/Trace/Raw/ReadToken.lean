import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Internal.Trace.Raw

open GoLean.Unicode.Utf8 (decodeRuneInString)
open GoLean.Unicode.Classification (isSpace)

private def scanPrefix (accept : Nat → Bool) : Nat → List Nat → Nat
  | 0, _ | _, [] => 0
  | fuel + 1, bytes =>
    let (rune, width) := decodeRuneInString bytes
    if accept rune then width + scanPrefix accept fuel (bytes.drop width) else 0

def trimTokenSpace (bytes : List Nat) : List Nat :=
  bytes.drop (scanPrefix (fun rune => isSpace rune) bytes.length bytes)

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:179–204. -/
def readToken (bytes : List Nat) : List Nat × List Nat :=
  let trimmed := trimTokenSpace bytes
  if (decodeRuneInString trimmed).1 == 35 then ([], [])
  else
    let size := scanPrefix (fun rune => !isSpace rune && rune != 35) trimmed.length trimmed
    (trimmed.take size, trimmed.drop size)

theorem readToken_comment (bytes : List Nat)
    (comment : (decodeRuneInString (trimTokenSpace bytes)).1 = 35) :
    readToken bytes = ([], []) := by
  simp [readToken, comment]

theorem readToken_reconstruct (bytes : List Nat)
    (nonComment : (decodeRuneInString (trimTokenSpace bytes)).1 ≠ 35) :
    (readToken bytes).1 ++ (readToken bytes).2 = trimTokenSpace bytes := by
  simp [readToken, nonComment]

end GoLean.Internal.Trace.Raw
