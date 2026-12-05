namespace GoLean.Archive.Tar

structure ReaderProfile where
  length : Nat
  chunk : Nat
  mode : Nat

structure HelperRead where
  count : Nat
  reply : String
  calls : List Nat
  deriving DecidableEq

private def terminal (p : ReaderProfile) : String :=
  if p.mode ≥ 2 then "source" else "eof"

private def scan (p : ReaderProfile) : Nat → Nat → Nat → HelperRead
  | 0, _, _ => ⟨0, "ok", []⟩
  | fuel+1, cursor, needed =>
    if needed == 0 then ⟨0, "ok", []⟩ else
    let amount := min (p.length - cursor) (min needed p.chunk)
    if amount == 0 ||
        (p.mode == 1 || p.mode == 2) && cursor + amount ≥ p.length then
      ⟨amount, terminal p, [needed]⟩
    else
      let tail := scan p fuel (cursor + amount) (needed - amount)
      ⟨amount + tail.count, tail.reply, needed :: tail.calls⟩

/-- Go 1.27.0, archive/tar/reader.go:856–866, bounded scripted readers. -/
def tryReadFull (p : ReaderProfile) (wanted : Nat) : HelperRead :=
  let r := scan p (wanted+1) 0 wanted
  { r with reply := if r.count == wanted && r.reply == "eof" then "ok" else r.reply }

/-- Go 1.27.0, archive/tar/reader.go:846–852. -/
def mustReadFull (p : ReaderProfile) (wanted : Nat) : HelperRead :=
  let r := tryReadFull p wanted
  {r with reply := if r.reply == "eof" then "unexpected-eof" else r.reply}

/-- Go 1.27.0, archive/tar/writer.go:696–706. -/
def ensureEOF (p : ReaderProfile) : HelperRead :=
  let r := tryReadFull p 1
  {r with reply := if r.count > 0 then "too-long" else if r.reply == "eof" then "ok" else r.reply}

/-- Go 1.27.0, archive/tar/reader.go:870–876. The payload is a fixed
prefix of the scripted source, whose exact bytes are checked in Go. -/
def readSpecialFile (p : ReaderProfile) : Nat × Nat × String :=
  let maximum := 1048576
  if p.length > maximum then (0, maximum+1, "field")
  else (p.length, p.length, if p.mode ≥ 2 then "source" else "ok")

structure DiscardResult where
  cursor : Nat
  reply : String
  seeks : List Nat
  reads : List Nat

/-- Go 1.27.0, archive/tar/reader.go:879–906. Mode 0 is nonseekable,
1 seeks normally, 2 fails the probe and 3 fails the relative skip. -/
def discard (p : ReaderProfile) (wanted mode : Nat) : DiscardResult :=
  let tries := wanted > 1 && mode != 0
  let skips := tries && mode != 2
  let seeks := if skips then [0,wanted-1] else if tries then [0] else []
  if skips && mode == 3 then ⟨0,"seek",seeks,[]⟩ else
    let cursor := if skips then wanted-1 else 0
    let copySize := wanted - cursor
    let r := scan p (copySize+1) cursor copySize
    let reply := if r.count == copySize then "ok" else if r.reply == "eof" then "unexpected-eof" else r.reply
    ⟨cursor + r.count, reply, seeks, r.calls⟩

/-- Go 1.27.0, archive/tar/common.go:742–749. -/
def isHeaderOnlyType (flag : Nat) : Bool := [49,50,51,52,53,54].contains flag

/-- Go 1.27.0, archive/tar/reader.go:839–842. -/
def zeroReaderRead (length : Nat) : List Nat := List.replicate length 0

/-- Go 1.27.0, archive/tar/writer.go:686–693. -/
def zeroWriterWrite (bytes : List Nat) : Nat × String :=
  let count := (bytes.takeWhile (· == 0)).length
  (count, if count == bytes.length then "ok" else "hole")

theorem tryReadFull_empty (p : ReaderProfile) : tryReadFull p 0 = ⟨0,"ok",[]⟩ := rfl
theorem mustReadFull_empty (p : ReaderProfile) : mustReadFull p 0 = ⟨0,"ok",[]⟩ := rfl
theorem ensureEOF_empty : (ensureEOF ⟨0,1,0⟩).reply = "ok" := rfl
theorem readSpecialFile_empty : readSpecialFile ⟨0,1,0⟩ = (0,0,"ok") := rfl
theorem discard_empty (p : ReaderProfile) (mode : Nat) : (discard p 0 mode).cursor = 0 := rfl
theorem isHeaderOnlyType_dir : isHeaderOnlyType 53 = true := rfl
theorem zeroReaderRead_length (n : Nat) : (zeroReaderRead n).length = n := by simp [zeroReaderRead]
theorem zeroWriterWrite_empty : zeroWriterWrite [] = (0,"ok") := rfl

end GoLean.Archive.Tar
