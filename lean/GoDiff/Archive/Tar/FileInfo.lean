import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.FileInfo

open GoLean.Archive.Tar

private def nameOf : Int → String
  | 0 => "folder/note"
  | 1 => "folder/other///"
  | 2 => ""
  | 3 => "/"
  | _ => "file"

private def infoText (i : TarInfo) : String :=
  s!"[{i.name}]:{i.size}:{i.mode}:{i.isDir}:{i.modification}"

private def headerText (v : InfoHeader) : String :=
  s!"[{v.name}]:{v.mode}:{v.kind}:{v.size}:[{v.link}]:{v.modified}:{v.uid}:{v.gid}:{v.user}:{v.group}:{v.access}:{v.change}:{v.maps}:{v.device}"

def main : IO Unit := runTuple fun row => do
  let [nm, size, rawMode, flag, modification, sourceMode, directory, source, names, stat, sys] := row
    | throw (IO.userError "expected tar file metadata")
  let h : TarHeaderInfo := ⟨nameOf nm, size, rawMode.toNat, flag.toNat, modification⟩
  let actualInfo := headerFileInfo h
  let changed := headerFileInfo {h with name := "new/value/", size := size + 1, flag := 53, mode := 0, modification := modification + 1}
  let sourceInfo := if source == 1 then actualInfo
    else ⟨nameOf nm, size, sourceMode.toNat, directory == 1, modification⟩
  let result := fileInfoHeader (if source == 0 then none
    else some ⟨sourceInfo, sys.toNat, names.toNat, stat.toNat, flag.toNat, "link"⟩)
  let text := (result.header.map headerText).getD "-"
  return s!"{infoText actualInfo} | {infoText changed} | {result.error}:{result.trace}:{text}"
