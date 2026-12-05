import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.PAXMetadata

open GoLean.Archive.Tar

private def pairs (m : PAXMap) : String :=
  String.intercalate "," ((m.mergeSort (fun a b => a.1 ≤ b.1)).map (fun (k,v) => s!"{k}={v}"))

private def timeField : Option (Int × Int) → String
  | none => "zero"
  | some (s,n) => s!"{s}:{n}"

def main : IO Unit := runTuple fun row => do
  let mode :: existing :: bytes := row | throw (IO.userError "expected PAX header profile")
  let body := String.ofList (bytes.map (fun b => Char.ofNat b.toNat))
  let records := parsePAX (if mode == 2 then .error "source" else .ok body)
  let parsed := match records with
    | .error msg => "!" ++ msg
    | .ok entries => pairs entries
  let mergeBody := if mode == 1 then String.ofList (body.toList.take (body.length - 6)) else body
  let merged := match parsePAX (.ok mergeBody) with
    | .error _ => "-"
    | .ok entries =>
      let initial : PAXHeader := { xattrs := if existing == 1 then some [("user.keep", "prior")] else none }
      let (status, h) := mergePAX initial entries
      let attrs := (h.xattrs.map pairs).getD "-"
      s!"{status}:{h.name}:{h.link}:{h.uname}:{h.gname}:{h.uid}:{h.gid}:{h.size}:{timeField h.atime}:{timeField h.mtime}:{timeField h.ctime}:{attrs}:{pairs h.records}"
  return s!"{parsed} | {merged}"
