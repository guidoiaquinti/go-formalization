import GoLean.Regexp.Syntax.CompileTree
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.CompileTree
open GoLean.Regexp.Syntax.CompilerPrimitives
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def decodeNodes : Nat → List Int → Array Node → Option (Array Node)
  | 0, [], result => some result
  | fuel + 1, op :: flags :: low :: high :: cap :: nr :: nc :: rest, result =>
    let runes := rest.take nr.toNat
    let children := (rest.drop nr.toNat).take nc.toNat
    decodeNodes fuel (rest.drop (nr.toNat + nc.toNat)) <|
      result.push ⟨op.toNat, flags.toNat, runes, children, low, high, cap, []⟩
  | _, _, _ => none

private def programWire (p : Program) : String :=
  let instructions := p.instructions.toList.map fun i =>
    s!"{i.op},{i.out},{i.arg}:" ++ String.intercalate "," (i.runes.toList.map toString)
  s!"{p.start},{p.numCap}:" ++ String.intercalate ";" instructions

private def fragmentWire (r : Update Fragment) : String :=
  let f := r.value
  s!"{f.index},{f.exits.head},{f.exits.tail},{f.nullable}:{programWire r.program}"

private def wire (format : α → String) : Except String α → String
  | .ok value => format value
  | .error reason => s!"panic:{reason}"

def main : IO Unit := runTuple fun row => do
  let width :: root :: budget :: flag :: fold :: nr :: nn :: rest := row
    | throw (IO.userError "expected regular expression compiler fixture")
  let runes := rest.take nr.toNat
  let some nodes := decodeNodes nn.toNat (rest.drop nr.toNat) #[]
    | throw (IO.userError "invalid compiler tree")
  return String.intercalate "|" [
    toString (minFoldRune fold), toString (repeatIsValid nodes root budget),
    fragmentWire (compileRune init runes flag.toNat),
    wire fragmentWire (compileFragment nodes width.toNat init root),
    wire programWire (compile nodes width.toNat root)]
