namespace GoLean.Encoding.Json.DecoderSkip

structure Cursor where
  depth : Int
  length : Int

structure Read where
  after : Cursor
  error : Option Nat

-- Read outcomes include the resulting cursor even when the read fails.
private def skipWhile (keepReading : Cursor → Bool) (cursor : Cursor) :
    List Read → Cursor × Option Nat
  | [] => (cursor, none)
  | read :: rest =>
    if keepReading cursor then
      match read.error with
      | some code => (read.after, some code)
      | none => skipWhile keepReading read.after rest
    else (cursor, none)

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L455-L464
def skipUntil (cursor : Cursor) (depth length : Int) (reads : List Read) :=
  skipWhile (fun c => c.depth > depth || (c.depth == depth && c.length < length)) cursor reads

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L442-L453
def skipValueRemainder (cursor : Cursor) (reads : List Read) :=
  if cursor.depth > 1 && cursor.length == 0 then
    skipWhile (fun c => c.depth ≥ cursor.depth) cursor reads
  else (cursor, none)

theorem skipUntil_atTarget (cursor : Cursor) (reads : List Read) :
    skipUntil cursor cursor.depth cursor.length reads = (cursor, none) := by
  cases reads <;> simp [skipUntil, skipWhile]

theorem skipValueRemainder_nonempty (cursor : Cursor) (reads : List Read)
    (h : cursor.length ≠ 0) :
    skipValueRemainder cursor reads = (cursor, none) := by
  simp [skipValueRemainder, h]

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L417-L440
-- The token trace includes the stopping state or the first read failure.
def skipValue (cursor : Cursor) (kind : Nat) (scalar : Read) (reads : List Read) :
    Cursor × Option Nat :=
  if kind == 123 || kind == 91 then
    match reads with
    | [] => (cursor, none)
    | first :: rest =>
      match first.error with
      | some code => (first.after, some code)
      | none => skipWhile (fun c => c.depth > cursor.depth) first.after rest
  else (scalar.after, scalar.error)

theorem skipValue_scalar (cursor : Cursor) (kind : Nat) (scalar : Read) (reads : List Read)
    (notObject : kind ≠ 123) (notArray : kind ≠ 91) :
    skipValue cursor kind scalar reads = (scalar.after, scalar.error) := by
  simp [skipValue, notObject, notArray]

theorem skipValue_arrayFirstError (cursor after : Cursor) (scalar : Read) (code : Nat)
    (rest : List Read) :
    skipValue cursor 91 scalar (⟨after, some code⟩ :: rest) = (after, some code) := rfl

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L413-L415
def skipTextValue (cursor : Cursor) (kind : Nat) (scalar : Read) (reads : List Read) :
    Cursor × Option Nat :=
  skipValue cursor kind scalar reads

theorem skipTextValue_forwards (cursor : Cursor) (kind : Nat) (scalar : Read)
    (reads : List Read) : skipTextValue cursor kind scalar reads =
      skipValue cursor kind scalar reads := rfl

end GoLean.Encoding.Json.DecoderSkip
