import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.PodsDirectories

open GoLean.Internal.Coverage.Pods

private def parseString (size : Int) (row : List Int) : String × List Int :=
  (String.ofList ((row.take size.toNat).map fun b => Char.ofNat b.toNat), row.drop size.toNat)

private def parseEntries : Nat → List Int → List DirectoryEntry × List Int
  | fuel + 1, kind :: size :: row =>
    let (name, remaining) := parseString size row
    let (entries, tail) := parseEntries fuel remaining
    (⟨name, kind != 0⟩ :: entries, tail)
  | _, row => ([], row)

private def parseDirectories : Nat → List Int → List Directory
  | fuel + 1, size :: row =>
    let (path, rest) := parseString size row
    match rest with
    | count :: remaining =>
      if count < 0 then ⟨path, none⟩ :: parseDirectories fuel remaining
      else
        let (entries, tail) := parseEntries count.toNat remaining
        ⟨path, some entries⟩ :: parseDirectories fuel tail
    | [] => []
  | _, _ => []

private def wire (path : String) : String :=
  String.intercalate "," (path.toList.map (toString ∘ Char.toNat))

def main : IO Unit := runTuple fun row => do
  let count :: data := row | throw (IO.userError "expected directory count and responses")
  match collectPods (parseDirectories count.toNat data) with
  | .error path => return "error:" ++ wire path
  | .ok pods =>
    let encoded := pods.map fun pod =>
      let counters := pod.counters.map fun entry =>
        s!"{wire entry.file.path}:{entry.file.origin}:{entry.pid}"
      String.intercalate "/" (wire pod.metaFile :: counters)
    return "[" ++ String.intercalate ";" encoded ++ "]"
