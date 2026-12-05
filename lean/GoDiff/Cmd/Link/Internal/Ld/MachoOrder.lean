import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.MachoOrder

open GoLean.Cmd.Link.Internal.Ld.MachoOrder

private def fixtures : List (String × String × Nat) :=
  [("runtime.text", "runtime.text", 0), ("runtime.text.1", "runtime.text.1", 0),
    ("runtime.text.3", "runtime.text.3", 0), ("runtime.etext", "runtime.etext", 0),
    ("text.a", "zText", 0), ("text.b", "aText", 0), ("go:itab.Example", "go:itab.Example", 1),
    ("type:Thing", "type:Thing", 1), ("type:.alg", "type:.alg", 1),
    ("go:link.pkghashExample", "go:link.pkghashExample", 1), (".hidden", ".hidden", 2),
    ("data.visible", "data.visible", 2), ("plugin.data", "plugin/fixture.marker", 1),
    ("dir.reader", "readdir_r", 4), ("host.ref", "host.ref", 5),
    ("undefined.ref", "undefined.ref", 6), ("tls.data", "tls.data", 3)]

private def render [ToString α] (values : List α) : String :=
  "[" ++ String.intercalate "," (values.map toString) ++ "]"

private def counts (symbols : List Symbol) : List Nat :=
  (List.range 3).map fun k => (symbols.filter (fun s => symkind s == k)).length

def main : IO Unit := runTuple fun row => do
  let strip :: mode :: mac :: amd :: sections :: reach :: static :: dynamic :: localMask :: hidden :: text := row
    | throw (IO.userError "expected Mach-O symbol fixture")
  let symbols := fixtures.zipIdx.map fun ((name, externalName, kind), id) =>
    Symbol.mk id name externalName kind (reach.toNat.testBit id) (static.toNat.testBit id)
      (dynamic.toNat.testBit id) (localMask.toNat.testBit id) (hidden.toNat.testBit id)
  let text := text.filterMap (fun x => symbols[x.toNat]?)
  let inode := mac != 0 && amd = 1
  let dyn := mode != 0
  let collected := collectmachosyms symbols text (strip = 1) dyn inode sections.toNat
  let ordered := machosymorder symbols text (strip = 1) dyn inode sections.toNat
  let ids := ordered.zipIdx.foldl (fun ids (symbol, i) => ids.set symbol.id (i : Int))
    (List.replicate symbols.length (-1))
  let exported := symbols.map (fun s => if machoShouldExport dyn (mode = 2) s then 1 else 0)
  let renamed := if (collected.any (fun s => s.id = 13 && s.externalName.endsWith "$INODE64")) then 1 else 0
  return s!"{render (symbols.map symkind)}|{render exported}|{render (collected.map Symbol.id)}:{render (counts collected)}:{renamed}|{render (ordered.map Symbol.id)}:{render ids}:{render (counts ordered)}"
