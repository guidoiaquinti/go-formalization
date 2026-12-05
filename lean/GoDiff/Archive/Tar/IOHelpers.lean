import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.IOHelpers

open GoLean.Archive.Tar

private def encode (xs : List Nat) : String := String.intercalate "." (xs.map toString)

private def showRead (r : HelperRead) : String :=
  s!"{r.count}:{r.reply}:{encode r.calls}"

def main : IO Unit := runTuple fun row => do
  let [length,chunk,ending,wanted,seek,flag,zeroLen,nonzero,specialLen] := row
    | throw (IO.userError "expected tar IO helper profile")
  let p : ReaderProfile := ⟨length.toNat, chunk.toNat, ending.toNat⟩
  let d := discard p wanted.toNat seek.toNat
  let (slen,spos,serr) := readSpecialFile {p with length := specialLen.toNat}
  let zero := zeroReaderRead zeroLen.toNat
  let input := if nonzero < 0 then zero else zero.set nonzero.toNat 17
  let (n,werr) := zeroWriterWrite input
  return s!"{d.cursor}:{d.reply}:{encode d.seeks}:{encode d.reads} | {showRead (ensureEOF p)} | {isHeaderOnlyType flag.toNat} | {showRead (mustReadFull p wanted.toNat)} | {showRead (tryReadFull p wanted.toNat)} | {slen}:{spos}:{serr} | {zero.length}:{encode zero} | {n}:{werr}"
