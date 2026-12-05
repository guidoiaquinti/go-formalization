import GoLean.Archive.Tar.ReaderRegular

namespace GoLean.Archive.Tar

structure RegularEntry where
  id : Nat
  size : Nat
  format : Nat
  body : Nat

structure ArchiveProfile where
  files : List RegularEntry
  failAt : Option Nat

private def padded (n : Nat) : Nat := n + (blockPadding n).toNat

private def streamSize (a : ArchiveProfile) : Nat :=
  a.files.foldl (fun stop e => stop + 512 + padded e.size) 1024

private def entryAt (offset start : Nat) : List RegularEntry → Option RegularEntry
  | [] => none
  | e :: tail => if offset == start then some e else entryAt offset (start + 512 + padded e.size) tail

structure NextState where
  cursor : Nat := 0
  regular : RegularReader := newReader
  body : Nat := 0

structure Advance where
  state : NextState
  result : String
  entry : Option RegularEntry := none

private def transfer (a : ArchiveProfile) (cursor count : Nat) : Nat × String :=
  let finish := cursor + count
  if let some failOffset := a.failAt then
    if failOffset < finish && failOffset < streamSize a then (max cursor failOffset, "source")
    else if finish > streamSize a then (streamSize a, "eof") else (finish, "ok")
  else if finish > streamSize a then (streamSize a, "eof") else (finish, "ok")

private def advanceCursor (a : ArchiveProfile) (s : NextState) (count : Nat) : NextState × String :=
  let (position, status) := transfer a s.cursor count
  ({s with cursor := position}, status)

private def readHeaderBlock (a : ArchiveProfile) (s : NextState) : NextState × String :=
  let (result, status) := advanceCursor a s 512
  (result, if status == "eof" && result.cursor > s.cursor then "unexpected" else status)

/-- Go 1.27.0 archive/tar/reader.go:70–177 in an archive of regular USTAR/GNU
entries. The header parser is abstracted by a known, validated entry table.
I/O phases, offsets, errors and installed regular-file states are explicit. -/
def readerNextInternal (a : ArchiveProfile) (s : NextState) : Advance := Id.run do
  let (discarded, err) := advanceCursor a s s.regular.remaining
  if err != "ok" then return ⟨discarded, if err == "eof" then "unexpected" else err, none⟩
  let (padded, err) := advanceCursor a discarded s.regular.padding
  if err != "ok" then return ⟨padded, err, none⟩
  let ready := {padded with regular := {padded.regular with padding := 0}}
  let (headerRead, err) := readHeaderBlock a ready
  if err != "ok" then return ⟨headerRead, err, none⟩
  if let some entry := entryAt ready.cursor 0 a.files then
    let setup := handleRegularFile headerRead.regular 48 entry.size
    return ⟨{headerRead with regular := setup.state, body := entry.body}, "ok", some entry⟩
  let (second, err) := readHeaderBlock a headerRead
  return ⟨second, if err == "ok" then "eof" else err, none⟩

/-- Go 1.27.0 archive/tar/reader.go:55–68 for local entry names. -/
def readerNext (a : ArchiveProfile) (s : NextState) : Advance :=
  if s.regular.sticky != "ok" then ⟨s, s.regular.sticky, none⟩ else
    let outcome := readerNextInternal a s
    {outcome with state := {outcome.state with
      regular := {outcome.state.regular with sticky := outcome.result}}}

structure EntryRead where
  state : NextState
  count : Nat
  status : String
  body : Nat

/-- With the same positional source, ordinary partial Read calls update the
remaining-file counter before the next advance. -/
def readBeforeNext (a : ArchiveProfile) (s : NextState) (count : Nat) : EntryRead :=
  if s.regular.sticky != "ok" then ⟨s, 0, s.regular.sticky, 0⟩
  else
    let allowed := min count s.regular.remaining
    let (progress, terminal) := advanceCursor a s allowed
    let err := if progress.cursor > s.cursor then "ok" else terminal
    let n := progress.cursor - s.cursor
    let remaining := s.regular.remaining - n
    let status := if err == "eof" && remaining > 0 then "unexpected"
      else if err == "ok" && remaining == 0 then "eof" else err
    let regular := {s.regular with remaining, sticky := if status == "eof" then "ok" else status}
    ⟨{progress with regular}, n, status, if n == 0 then 0 else s.body⟩

theorem readerNext_sticky (a : ArchiveProfile) (s : NextState) (sticky : s.regular.sticky ≠ "ok") :
    readerNext a s = ⟨s, s.regular.sticky, none⟩ := by simp [readerNext, sticky]

theorem readerNextInternal_empty :
    (readerNextInternal ⟨[], none⟩ {}).result = "eof" := rfl

end GoLean.Archive.Tar
