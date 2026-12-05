import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.HeaderMethods

open GoLean.Archive.Tar

private def wire (s : String) : String :=
  String.intercalate "." (s.toList.map (fun x => toString x.toNat))

private def reason (code : Int) : String :=
  match code with
  | 0 => ""
  | 1 => "name is too long"
  | 2 => "mode cannot fit"
  | 3 => "detail; and detail"
  | _ => "trailing punctuation:"

def main : IO Unit := runTuple fun row => do
  let mode :: flag :: size :: secs :: nanos :: offset :: zero :: namelen :: payload := row
    | throw (IO.userError "expected header method fixture")
  let name := String.ofList ((payload.take namelen.toNat).map (fun c => Char.ofNat c.toNat))
  let codes := payload.drop namelen.toNat
  let t := headerFileInfoModTime ⟨secs,nanos.toNat,offset,zero == 1⟩
  let clock := if t.zero then "zero" else s!"{t.seconds}:{t.nanos}:{t.offset}"
  let isDir := headerFileInfoIsDir mode flag.toNat
  let n := wire (headerFileInfoName name isDir)
  let info := wire (headerFileInfoString name mode size flag.toNat t)
  let error := wire (headerErrorError (codes.map reason))
  return s!"{isDir}|{clock}|{headerFileInfoMode mode flag.toNat}|{n}|{headerFileInfoSize size}|{info}|{headerFileInfoSys 1}|{error}"
