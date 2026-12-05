namespace GoLean.Cmd.Link.Internal.Ld.OutBufStorage

structure Storage where
  offset : Int
  mapped : List Nat
  heap : List Nat
  isView : Bool

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:95–104. A view
keeps the existing storage and translates the unsigned offset to int64. -/
def view (out : Storage) (start : BitVec 64) : Storage :=
  {out with offset := start.toInt, isView := true}

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:147–149. -/
def isMmapped (out : Storage) : Bool := !out.mapped.isEmpty

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:162–179 and
outbuf_mmap.go:16–51. On successful remap append heap contents to the
mapping, retaining the cursor. A mapped view panics before mutation. -/
def copyHeap (out : Storage) : Nat × Storage :=
  if !isMmapped out then (0, out)
  else if out.isView then (2, out)
  else (1, {out with mapped := out.mapped ++ out.heap, heap := []})

structure Location where
  status : Nat
  position : Int
  state : Storage

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:188–215. Choose
the write region and grow heap storage below the flush threshold.
Status 0 selects the mapping, 1 selects the heap, and 2 is the view panic. -/
def writeLoc (out : Storage) (count : Int) : Location :=
  let mapLen : Int := out.mapped.length
  if out.offset+count ≤ mapLen then ⟨0, out.offset, out⟩
  else
    let pos := out.offset-mapLen
    let extra := (pos+count).toNat-out.heap.length
    if extra = 0 then ⟨1, pos, out⟩
    else if out.isView then ⟨2, 0, out⟩
    else ⟨1, pos, {out with heap := out.heap ++ List.replicate extra 0}⟩

theorem view_offset (out : Storage) (start : BitVec 64) :
    (view out start).offset = start.toInt := rfl
theorem isMmapped_empty (out : Storage) (empty : out.mapped = []) :
    isMmapped out = false := by simp [isMmapped, empty]
theorem copyHeap_unmapped (out : Storage) (empty : isMmapped out = false) :
    copyHeap out = (0, out) := by simp [copyHeap, empty]
theorem writeLoc_mapped (out : Storage) (count : Int)
    (fits : out.offset+count ≤ (out.mapped.length : Int)) :
    writeLoc out count = ⟨0, out.offset, out⟩ := by simp [writeLoc, fits]

end GoLean.Cmd.Link.Internal.Ld.OutBufStorage
