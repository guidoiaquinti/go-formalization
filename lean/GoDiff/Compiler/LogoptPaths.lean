import GoLean.Compiler.LogoptPaths
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.LogoptMetadata GoLean.Compiler.LogoptPaths

private def wire (bytes : GoLean.Net.Url.URLBytes) : String :=
  String.intercalate "," (bytes.map (toString ·.toNat))

private def locationWire (loc : DiagnosticLocation) : String :=
  let ((a,b),(c,d)) := loc.range
  s!"{wire loc.uri}:{a},{b},{c},{d}"

def main : IO Unit := runTuple fun row => do
  let windows :: hasRoot :: nested :: line :: col :: endLine :: endCol :: raw := row |
    throw (IO.userError "expected filename and position metadata")
  let path ← raw.mapM (wordInput 8)
  let root := if hasRoot == 0 then [] else "/tool root".toUTF8.data.toList.map UInt8.toBitVec
  let a : SourcePoint := ⟨path,normalizedPosition 0 line.toNat col.toNat⟩
  let b : SourcePoint := ⟨[],normalizedPosition 0 endLine.toNat endCol.toNat⟩
  let windows := windows != 0
  let depth := nested.toNat
  let ps := a :: (List.range depth).map (fun i => if i%2==0 then a else b)
  let qs := b :: (List.range depth).map (fun i => if i%2==0 then b else a)
  let initial : DiagnosticRelated := ⟨⟨[],((0,0),(0,0))⟩,[112]⟩
  let related := appendInlinedPos windows root ps qs [initial]
  let items := related.map (fun r => locationWire r.location ++ ":" ++ wire r.message)
  return String.intercalate "|" [wire (fixSlash windows path),wire (uprootedPath root path),
    wire (uriIfy windows path),toString (isWindowsDriveURIPath path),locationWire (newLocation windows root a b),
    String.intercalate "/" items]
