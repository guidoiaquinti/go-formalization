import GoLean.Mime.QuotedPrintable.Helpers

namespace GoLean.Mime.QuotedPrintable

structure ReaderState where
  line : List (BitVec 8)
  readError : Nat

def newReader : ReaderState := ⟨[],0⟩

abbrev ReadLine (Source : Type) := Source → List (BitVec 8) × Nat × Source

private def prepare (line : List (BitVec 8)) (error : Nat) : ReaderState :=
  let hasLF := line.getLast? == some 10
  let hasCR := (line.drop (line.length-2)) == [13,10]
  let trimmed := (line.reverse.dropWhile fun b => isQPDiscardWhitespace (Int.ofNat b.toNat)).reverse
  if trimmed.getLast? == some 61 then
    let suffix := (line.drop trimmed.length).dropWhile isWhitespace
    let remaining := trimmed.dropLast
    let valid := suffix.head? == some 10 || suffix.take 2 == [13,10] ||
      (suffix.isEmpty && !remaining.isEmpty && error == 1)
    ⟨remaining, if valid then error else 4⟩
  else
    ⟨trimmed ++ (if hasCR then [13,10] else if hasLF then [10] else []),error⟩

private def readByte (line : List (BitVec 8)) : Except Nat (BitVec 8 × List (BitVec 8)) :=
  match line with
  | [] => .error 1
  | byte :: rest =>
    if byte == 61 then
      match readHexByte rest with
      | .ok value => .ok (BitVec.ofNat 8 value,rest.drop 2)
      | .error code =>
        if !rest.isEmpty && rest.head? != some 13 && rest.head? != some 10 then
          .ok (byte,rest)
        else .error (if code == 256 then 5 else 256+code)
    else if byte == 9 || byte == 13 || byte == 10 || byte.toNat ≥ 128 ||
        (32 ≤ byte.toNat && byte.toNat ≤ 126) then .ok (byte,rest)
    else .error (512+byte.toNat)

private def loop (read : ReadLine Source) (capacity : Nat) :
    Nat → ReaderState → Source → List (BitVec 8) →
      ReaderState × Source × List (BitVec 8) × Nat
  | 0, state, source, output => (state,source,output.reverse,0)
  | fuel+1, state, source, output =>
    if output.length ≥ capacity then (state,source,output.reverse,0)
    else if state.line.isEmpty then
      if state.readError != 0 then (state,source,output.reverse,state.readError)
      else
        let (line,error,rest) := read source
        loop read capacity fuel (prepare line error) rest output
    else
      match readByte state.line with
      | .error error => (state,source,output.reverse,error)
      | .ok (byte,rest) =>
        loop read capacity fuel {state with line := rest} source (byte :: output)

/-- Go 1.27.0 mime/quotedprintable/reader.go:73–143.
ReadSlice is modeled as a separate callback and the budget covers the finite script. -/
def readerRead (read : ReadLine Source) (budget : Nat) (state : ReaderState)
    (source : Source) (capacity : Nat) : ReaderState × Source × List (BitVec 8) × Nat :=
  loop read capacity budget state source []

theorem newReader_initial : newReader = ⟨[],0⟩ := rfl

theorem readerRead_zero (read : ReadLine Source) (budget : Nat) (state : ReaderState)
    (source : Source) : readerRead read budget state source 0 = (state,source,[],0) := by
  cases budget <;> rfl

end GoLean.Mime.QuotedPrintable
