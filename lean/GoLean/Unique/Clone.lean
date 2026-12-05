namespace GoLean.Unique

structure StringCell where
  bytes : List Nat
  storage : Nat
  deriving Inhabited

/-- Go 1.27.0 unique/clone.go:21–27 and internal/stringslite/strings.go:115–122.
A cell index abstracts one direct string offset. The caller supplies unused
storage IDs for the copies; indirect fields are absent from the sequence. -/
def clone (cells : Array StringCell) (sequence : List Nat) (firstFresh : Nat) : Array StringCell :=
  sequence.zipIdx.foldl (fun out (index,i) =>
    let cell := out[index]!
    out.set! index { cell with storage := if cell.bytes.isEmpty then 0 else firstFresh+i }) cells

theorem clone_emptySequence (cells : Array StringCell) (fresh : Nat) :
    clone cells [] fresh = cells := rfl

theorem clone_nonemptyCopies :
    (clone #[⟨[65],1⟩] [0] 2)[0]!.storage = 2 := rfl

end GoLean.Unique
