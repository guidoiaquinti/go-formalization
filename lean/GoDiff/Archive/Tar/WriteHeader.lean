import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.WriteHeader

open GoLean.Archive.Tar

private def headerName (id : Int) (slash : Bool) : String :=
  s!"file{id}" ++ if slash then "/" else ""

private def fieldText (h : WriteHeaderSpec) : String :=
  s!"{h.name}:{h.flag}:{h.format}:{h.size}:{h.mode}:{h.uid}:{h.mtime}:{h.half}:{h.access}"

private def sparseBytes (bytes : List Nat) : String :=
  let values := (bytes.zipIdx).filterMap fun (b, i) => if b == 0 then none else some s!"{i}:{b}"
  String.intercalate "," values

def main : IO Unit := runTuple fun row => do
  let [width, id, slash, flag, requested, size, mode, uid, mtime, half, access, writable, remaining, padding, failCall, partialCount] := row
    | throw (IO.userError "expected tar header profile")
  let spec : WriteHeaderSpec := ⟨headerName id (slash == 1), flag.toNat, requested.toNat,
    size, mode, uid, mtime, half == 1, access == 1⟩
  let allowed := allowedFormats width.toNat spec
  let keys := ["atime", "mtime", "size", "uid"]
  let pax := keys.filterMap fun key => (allowed.pax.lookup key).map fun value => s!"{key}={value}"
  let first := s!"{allowed.flags}:{allowed.status}:{String.intercalate "," pax}"
  if writable == 0 then return first ++ " | -"
  let result := writerWriteHeader width.toNat remaining.toNat padding.toNat failCall.toNat partialCount.toNat spec
  let current := (result.current.map fieldText).getD "-"
  let events := result.events.map fun e => s!"{e.bytes.length}:{e.accepted}[{sparseBytes e.bytes}]"
  return s!"{first} | {result.remaining}:{result.padding}:{result.sticky}:{result.status}:{current}:{String.intercalate ";" events}"
