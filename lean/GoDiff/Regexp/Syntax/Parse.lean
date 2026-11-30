import GoLean.Regexp.Syntax.Parse
import GoDiff.Regexp.Syntax.UnicodeCatalog
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.Parse
open GoLean.Regexp.Syntax.ParserStack (literal Bytes Outcome)
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def nums (data : List Int) : String := String.intercalate "," (data.map toString)

private def encoded (data : Bytes) : String := nums (data.map Int.ofNat)

private def tree (nodes : Array Node) : Nat → Nat → String
  | 0, _ => "depth"
  | fuel+1, root =>
    let n := nodes[root]!
    let children := String.intercalate "," (n.children.map (tree nodes fuel ∘ Int.toNat))
    s!"{n.op},{n.flags},{n.capture},{n.minimum},{n.maximum}/{nums n.runes}/{encoded n.name}({children})"

private def parsed : Except Issue Parsed → String
  | .error (code,expr) => code ++ ":" ++ encoded expr
  | .ok view => tree view.nodes (view.nodes.size+1) view.root

private def result : Outcome → String
  | .error (code,expr) => code ++ ":" ++ encoded expr
  | .ok bytes => encoded bytes

def main (args : List String) : IO Unit := do
  let [path] := args | throw (IO.userError "expected Unicode catalog path")
  let catalog ← GoDiff.Regexp.Syntax.UnicodeCatalog.load path
  let aliases := GoLean.Regexp.Syntax.UnicodeClasses.initAliases catalog
  runTuple fun row => do
    let flags :: prior :: textLength :: data := row
      | throw (IO.userError "expected regexp parse row")
    let bytes := data.map Int.toNat
    let s := bytes.take textLength.toNat
    let rest := bytes.drop textLength.toNat
    let flags := BitVec.ofInt 16 flags
    let state := initial flags
    let parser := if prior != 0 then literal (literal state.parser 65) 98 else state.parser
    let machine : Machine := { parser, scratch := [(90,92)] }
    let (updated, outcome) := parseClass catalog aliases machine (91 :: rest)
    let changed := updated.parser
    let nodes := changed.pool.nodes.map (·.node)
    let stack := String.intercalate ":" (changed.stack.map (tree nodes (nodes.size+1)))
    let scratch := updated.scratch.flatMap (fun (lo,hi) => [lo,hi])
    let one := parsed (parse catalog aliases s flags)
    let two := parsed (publicParse catalog aliases s flags)
    return s!"{one}|{two}|{result outcome};{changed.pool.allocations},{changed.runeCount},{changed.repeats};{stack};{encoded scratch}"
