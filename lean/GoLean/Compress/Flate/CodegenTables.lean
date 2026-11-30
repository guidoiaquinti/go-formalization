import GoLean.Compress.Flate.HCode

namespace GoLean.Compress.Flate.CodegenTables

structure Symbol where
  group : Nat
  index : Nat
  count : Nat
  word : HCode

private def checkedSymbol (s : Symbol) : Bool :=
  if s.group == 0 then s.index < 256 else s.index < 30

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:174–202.
Omitted histogram entries have zero frequency. Nonzero hcodes are compared
by their entire packed word; padding histogram entries are ignored. -/
def canReuse (symbols : List Symbol) : Bool :=
  symbols.all fun s => !checkedSymbol s || s.count == 0 || !hCodeZero s.word

private def sizes : Nat → Nat → List (Nat × Nat)
  | _, 0 => []
  | count, fuel + 1 =>
    if count >= 3 then
      let n := min 6 count
      (16, n - 3) :: sizes (count - n) fuel
    else List.replicate count (0,0)

private def zeroRun : Nat → Nat → List (Nat × Nat)
  | _, 0 => []
  | count, fuel + 1 =>
    if count >= 11 then
      let n := min 138 count
      (18, n - 11) :: zeroRun (count - n) fuel
    else if count >= 3 then [(17, count - 3)]
    else List.replicate count (0,0)

private def encodeRun (size count : Nat) : List (Nat × Nat) :=
  if size == 0 then zeroRun count (count + 1)
  else
    (size, 0) :: (sizes (count - 1) count).map fun (symbol, extra) =>
      (if symbol == 0 then size else symbol, extra)

private def encodeRuns : Nat → List Nat → List (Nat × Nat)
  | 0, _ | _, [] => []
  | fuel + 1, b :: bs =>
    let run := bs.takeWhile (· == b)
    encodeRun b (run.length + 1) ++ encodeRuns fuel (bs.drop run.length)

structure Generated where
  buffer : List Nat
  frequencies : List Nat

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:280–363.
After writing the size stream and its sentinel, the encoding overwrites
its prefix. The model retains the untouched suffix of the original buffer. -/
def generateCodegen (literal offset old : List Nat) : Generated :=
  let lengths := literal ++ offset
  let symbols := encodeRuns lengths.length lengths
  let encoded := symbols.flatMap fun (symbol, extra) =>
    if symbol >= 16 then [symbol, extra] else [symbol]
  let raw := lengths ++ [255] ++ old.drop (lengths.length + 1)
  let written := encoded ++ [255]
  ⟨written ++ raw.drop written.length,
    (List.range 19).map fun i => (symbols.filter (fun (symbol, _) => symbol == i)).length⟩

theorem canReuse_missingLiteral (symbols : List Symbol) :
    canReuse (⟨0, 0, 1, 0⟩ :: symbols) = false := rfl

theorem generateCodegen_empty (old : List Nat) :
    (generateCodegen [] [] old).buffer = 255 :: old.drop 1 ∧
      (generateCodegen [] [] old).frequencies = List.replicate 19 0 := ⟨rfl, rfl⟩

end GoLean.Compress.Flate.CodegenTables
