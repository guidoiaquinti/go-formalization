import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.DirectoryEnd

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let mode :: fallback :: raw := row | throw (IO.userError "expected read mode, probe and ZIP bytes")
  let bytes := raw.map Int.toNat |>.toArray
  let read : EndRead := fun off len =>
    let available := bytes.extract off.toNat (off.toNat + len)
    let code := if mode == 2 then 2 else if mode == 1 || available.size < len then 1 else 0
    (available.toList, code)
  match readDirectoryEnd read bytes.size (fun _ => fallback != 0) with
  | .error code => return s!"error:{code}"
  | .value r base =>
    let comment := String.intercalate "," (r.comment.map toString)
    return s!"{r.disk}:{r.directoryDisk}:{r.recordsOnDisk}:{r.records}:{r.size}:{r.offset}:{base}:{comment}"
