namespace GoLean.Archive.Tar

structure SparseFragment where
  length : Nat
  byte : Nat

structure SparseReadResult where
  bytes : List Nat
  logical : Nat
  physical : Nat
  reply : String
  deriving DecidableEq

private def total (fragments : List SparseFragment) : Nat :=
  fragments.foldl (fun n f => n + f.length) 0

private def dense (fragments : List SparseFragment) : Nat :=
  fragments.foldl (fun n f => if f.byte == 0 then n else n + f.length) 0

private def materialize (fragments : List SparseFragment) : List Nat :=
  fragments.flatMap (fun f => List.replicate f.length f.byte)

/-- Go 1.27.0, archive/tar/reader.go:830–832. -/
def sparseFileReaderLogicalRemaining (fileEnd position : Nat) : Nat := fileEnd - position
/-- Go 1.27.0, archive/tar/reader.go:833–835. Delegates to the dense source. -/
def sparseFileReaderPhysicalRemaining (denseRemaining : Nat) : Nat := denseRemaining

/-- Go 1.27.0, archive/tar/reader.go:737–775. The bounded valid dense
source contains exactly the bytes for the data fragments. -/
def sparseFileReaderRead (fragments : List SparseFragment) (request : Nat) : SparseReadResult :=
  let bytes := (materialize fragments).take request
  let logical := total fragments - bytes.length
  let physical := dense fragments - (bytes.filter (· != 0)).length
  ⟨bytes, logical, physical, if request ≥ total fragments then "eof" else "ok"⟩

structure SparseCopyResult where
  count : Nat := 0
  position : Nat := 0
  used : Nat := 0
  cursor : Nat := 0
  bytes : List Nat := []
  reply : String := "ok"
  events : List String := []

private def write (byte count budget : Nat) (s : SparseCopyResult) : Nat × SparseCopyResult :=
  let accepted := min count (budget - s.cursor)
  let padding := if accepted == 0 then [] else List.replicate (s.cursor - s.bytes.length) 0
  (accepted, {
    s with
    cursor := s.cursor + accepted
    bytes := s.bytes ++ padding ++ List.replicate accepted byte
    reply := if accepted < count then "sink" else "ok"
    events := s.events ++ [s!"w{count}:{accepted}"]
  })

private def seek (amount : Nat) (fail : Bool) (s : SparseCopyResult) : SparseCopyResult :=
  { s with
    position := s.position + amount
    cursor := if fail then s.cursor else s.cursor + amount
    reply := if fail then "seek" else "ok"
    events := s.events ++ [s!"s{amount}"]
  }

/-- Go 1.27.0, archive/tar/reader.go:777–828. A supported seeker
uses source-sized data fragments and skips holes, writing a last zero if
needed. Modes 0 and 2 use the buffered copy path, mode 2 after a failed
probe. Mode 3 fails on the first hole seek. The byte-budgeted sink
limits writes to a bounded output position. -/
def sparseFileReaderWriteTo (fragments : List SparseFragment) (mode budget : Nat) : SparseCopyResult := Id.run do
  let mut result : SparseCopyResult := {events := if mode == 0 then [] else ["s0"]}
  if mode == 0 || mode == 2 then
    let bytes := materialize fragments
    let accepted := min bytes.length budget
    return {
      result with
      count := accepted
      position := bytes.length
      used := dense fragments
      cursor := accepted
      bytes := bytes.take accepted
      reply := if accepted < bytes.length then "sink" else "ok"
      events := result.events ++ (if bytes.isEmpty then [] else [s!"w{bytes.length}:{accepted}"])
    }
  for fragment in fragments do
    if fragment.length == 0 then continue
    if fragment.byte != 0 then
      let (accepted, s) := write fragment.byte fragment.length budget result
      result := {s with position := s.position + accepted, used := s.used + fragment.length}
    else
      let last := result.used == dense fragments
      result := seek (fragment.length - (if last then 1 else 0)) (mode == 3) result
      if last && result.reply == "ok" then
        let (_, s) := write 0 1 budget result
        result := {s with position := s.position + 1}
    if result.reply != "ok" then return {result with count := result.position}
  return {result with count := result.position}

theorem sparseFileReaderRead_empty (n : Nat) :
    sparseFileReaderRead [] n = ⟨[], 0, 0, "eof"⟩ := by
  simp [sparseFileReaderRead, materialize, total, dense]
theorem sparseFileReaderWriteTo_empty : (sparseFileReaderWriteTo [] 0 0).position = 0 := rfl
theorem sparseFileReaderLogicalRemaining_end (n : Nat) :
    sparseFileReaderLogicalRemaining n n = 0 := Nat.sub_self n
theorem sparseFileReaderPhysicalRemaining_exact (n : Nat) :
    sparseFileReaderPhysicalRemaining n = n := rfl

end GoLean.Archive.Tar
