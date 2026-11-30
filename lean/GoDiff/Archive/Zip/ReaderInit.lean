import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.ReaderInit
import GoLean.Archive.Zip.DirectoryHeader

open GoLean.Archive.Zip

private def render (bytes : List Nat) := String.intercalate "," (bytes.map toString)

private def scanEntries (bytes : Array Nat) : Nat → Nat → List InitEntry → List InitEntry × Nat
  | 0, _, entries => (entries.reverse, 1)
  | fuel + 1, pos, entries =>
    let (err, h) := readDirectoryHeader (bytes.extract pos bytes.size)
    if err != 0 then (entries.reverse, if err == 2 then 6 else err)
    else
      let next := pos + 46 + h.name.length + h.extra.length + h.comment.length
      scanEntries bytes fuel next (⟨h.name, h.offset⟩ :: entries)

def main : IO Unit := runTuple fun row => do
  let strict :: mode :: directoryPos :: raw := row | throw (IO.userError "expected reader config and archive")
  let bytes := raw.map Int.toNat |>.toArray
  let fault (pos : Int) := mode == 4 || (mode == 2 && pos == directoryPos)
  let eof (pos : Int) := mode == 3 && pos == directoryPos
  let read : EndRead := fun pos len =>
    let data := bytes.extract pos.toNat (pos.toNat + len)
    if fault pos then ([], 2)
    else if eof pos then ([], 1)
    else (data.toList, if data.size < len then 1 else 0)
  let compat := fun pos => !fault pos && !eof pos &&
    (readDirectoryHeader (bytes.extract pos.toNat bytes.size)).1 == 0
  let directory := fun pos =>
    if fault pos then ([], 2)
    else if eof pos then ([], 1)
    else scanEntries bytes (bytes.size / 46 + 1) pos.toNat []
  let r := readerInit read bytes.size compat directory (strict != 0)
  let listing := String.intercalate ";" (r.entries.map fun e => s!"{e.offset}:{render e.name}")
  return s!"{r.err}:{r.initialized}:{r.nonnilFiles}:{r.base}|{render r.comment}|{listing}"
