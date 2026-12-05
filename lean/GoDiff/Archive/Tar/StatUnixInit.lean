import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.StatUnixInit

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let flag :: fields := row | throw (IO.userError "expected type flag and stat metadata")
  let header : UnixHeader Int := ⟨0, 0, (-62135596800, 0), (-62135596800, 0), 0, 0, flag⟩
  let metadata : Option UnixStatMetadata ← match fields with
    | [] => pure none
    | [uid, gid, aSec, aNano, mSec, mNano, cSec, cNano] =>
      pure (some ⟨uid.toNat, gid.toNat, ⟨⟨aSec, aNano.toNat⟩,
        ⟨mSec, mNano.toNat⟩, ⟨cSec, cNano.toNat⟩⟩, 0⟩)
    | _ => throw (IO.userError "expected ids and stat times")
  let installed := statUnixInit none
  let identity := match installed with
    | some .statUnix => "statUnix"
    | some .other => "other"
    | none => "none"
  return match invokeSysStat installed metadata .other flag.toNat header with
  | .error () => "error"
  | .ok out =>
    s!"{identity} {out.uid} {out.gid} {out.access.1} {out.access.2} {out.change.1} {out.change.2} {out.other}"
