import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.StatUnix

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let platform :: flag :: fields := row | throw (IO.userError "expected stat metadata profile")
  let header : UnixHeader Int := ⟨71, 72, (-73, 74), (-75, 76), -8796093022208, 17592186044416, flag⟩
  let layout : UnixDeviceLayout := if platform = 0 then .linux else if platform = 1 then .darwin else .other
  let metadata : Option UnixStatMetadata ← match fields with
    | [] => pure none
    | [uid, gid, dev, aSec, aNano, mSec, mNano, cSec, cNano] =>
      pure (some ⟨uid.toNat, gid.toNat, ⟨⟨aSec, aNano.toNat⟩,
        ⟨mSec, mNano.toNat⟩, ⟨cSec, cNano.toNat⟩⟩, ← wordInput 64 dev⟩)
    | _ => throw (IO.userError "expected stat ids, device and three timespecs")
  return match statUnix metadata layout flag.toNat header with
  | .error () => "error"
  | .ok out =>
    s!"{out.uid} {out.gid} {out.access.1} {out.access.2} {out.change.1} {out.change.2} {out.major} {out.minor} {out.other}"
