namespace GoLean.Encoding.Json.StreamOptions

/-- Whether the V1 constructor wraps the reader before passing it to jsontext. -/
def newDecoder (isBytesBuffer : Bool) : Bool := isBytesBuffer

/-- V1 default options are installed and the supplied writer is retained. -/
def newEncoder : Bool × Bool := (true, true)

/-- New option value and whether the legacy options object is replaced. -/
def useNumber (old : Bool) : Bool × Bool := (true, !old)

def disallowUnknownFields (old : Bool) : Bool × Bool := (true, !old)

def setEscapeHTML (old on : Bool) : Bool × Bool := (on, old != on)

def setIndent (indentPrefix indent : List Nat) : List Nat × List Nat := (indentPrefix, indent)

def buffered (unread : List Nat) : List Nat := unread

private def whitespace (b : Nat) : Bool :=
  b == 32 || b == 10 || b == 13 || b == 9

def inputOffset (offset : Nat) (peeked eof : Bool) (unread : List Nat) : Nat :=
  if peeked || eof then
    match unread.dropWhile whitespace with
    | [] => offset
    | b :: rest =>
      offset + (unread.length - (rest.length + 1)) + (if eof && (b == 44 || b == 58) then 1 else 0)
  else offset

theorem newDecoder_bytesBuffer : newDecoder true = true := rfl
theorem newEncoder_keepsWriter : newEncoder.2 = true := rfl
theorem useNumber_alreadySet : useNumber true = (true, false) := rfl
theorem disallowUnknownFields_unset : disallowUnknownFields false = (true, true) := rfl
theorem setEscapeHTML_same (b : Bool) : setEscapeHTML b b = (b, false) := by
  cases b <;> rfl
theorem setIndent_prefix (p i : List Nat) : (setIndent p i).1 = p := rfl
theorem buffered_exact (unread : List Nat) : buffered unread = unread := rfl
theorem inputOffset_whitespaceEOF (n : Nat) : inputOffset n false true [32, 10, 9, 13] = n := rfl
theorem inputOffset_eofColon (n : Nat) : inputOffset n false true [32, 58] = n + 2 := rfl
theorem inputOffset_peekColon (n : Nat) : inputOffset n true false [32, 58] = n + 1 := rfl

end GoLean.Encoding.Json.StreamOptions
