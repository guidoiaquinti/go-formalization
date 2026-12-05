import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.Pods

open GoLean.Internal.Coverage.Pods

private def decode : Nat → List Int → List File
  | fuel + 1, origin :: size :: bytes =>
    let path := String.ofList ((bytes.take size.toNat).map fun b => Char.ofNat b.toNat)
    ⟨path, origin⟩ :: decode fuel (bytes.drop size.toNat)
  | _, _ => []

private def wire (path : String) : String :=
  String.intercalate "," (path.toList.map (toString ∘ Char.toNat))

private def render (pods : List Pod) : String :=
  let parts := pods.map fun pod =>
    let counters := pod.counters.map fun entry =>
      s!"{wire entry.file.path}:{entry.file.origin}:{entry.pid}"
    String.intercalate "/" (wire pod.metaFile :: counters)
  "[" ++ String.intercalate ";" parts ++ "]"

def main : IO Unit := runTuple fun row => do
  let count :: data := row | throw (IO.userError "expected file count and files")
  let files := decode count.toNat data
  return s!"{render (collectPodsImpl files)} {render (collectPodsFromFiles (files.map File.path))}"
