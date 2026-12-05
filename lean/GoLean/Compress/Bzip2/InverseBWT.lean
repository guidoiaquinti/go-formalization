namespace GoLean.Compress.Bzip2

structure InverseBWTResult where
  first : Nat
  table : Array Nat
  counts : Array Nat

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:456–470.
The supported input has a matching 256-entry histogram, a valid origin,
and fewer than 2^24 entries initially containing only byte values. -/
def inverseBWT (table : Array Nat) (origin : Nat) (counts : Array Nat) : InverseBWTResult :=
  let (cursors, _) := (List.range 256).foldl (fun (cursors, sum) i =>
    let count := cursors[i]!
    (cursors.set! i sum, sum + count)) (counts, 0)
  let (packed, cursors) := (List.range table.size).foldl (fun (packed, cursors) i =>
    let byte := packed[i]! &&& 255
    let next := cursors[byte]!
    (packed.set! next (packed[next]! ||| (i <<< 8)), cursors.set! byte (next + 1))) (table, cursors)
  ⟨packed[origin]! >>> 8, packed, cursors⟩

theorem inverseBWT_singleton :
    let result := inverseBWT #[65] 0 ((Array.replicate 256 0).set! 65 1)
    result.first = 0 ∧ result.table = #[65] := by
  set_option maxRecDepth 8192 in
    decide

end GoLean.Compress.Bzip2
