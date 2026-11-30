import GoLean.Regexp.Syntax.ParserStack
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.ParserStack
open GoLean.Regexp.Syntax.TreeMetadata (Node)
open GoLean.Regexp.Syntax.ParserLeading (Entry)

private def nums (values : List Int) : String := String.intercalate "," (values.map toString)

private def bytes (values : Bytes) : String := nums (values.map Int.ofNat)

private def captureNodes (s : State) : String :=
  String.intercalate ":" ((s.pool.nodes.toList.drop 1).map (fun e => bytes e.node.name))

private def trace (s : State) (out : Nat) : String :=
  let states := s.pool.nodes.toList.drop 1 |>.map fun e =>
    let n := e.node
    s!"{n.op},{n.flags},{n.minimum},{n.maximum},{n.capture},{e.freeNext},0,0,{n.name.length}/{nums n.runes}/{nums n.children}"
  let graph := s!"{out},{s.pool.free},{s.pool.allocations};" ++ String.intercalate ":" states
  s!"{s.flags.toNat},{s.captureCount},{s.runeCount},{s.repeats},{nums (s.stack.map Int.ofNat)};" ++
    graph ++ ";" ++ captureNodes s

private def result : Outcome → String
  | .ok text => bytes text
  | .error (code,expr) => code ++ ":" ++ bytes expr

private def classRunes (shape : Nat) : List Int :=
  match shape with
  | 0 => [97,97]
  | 1 => [65,65,97,97]
  | 2 => [0x100,0x101]
  | 3 => [107,107,0x212a,0x212a]
  | _ => [10,15,19,25]

private def fixture (count lower upper lowerFlags upperFlags source flags free captures : Nat) : State :=
  let n1 : Node := ⟨lower, lowerFlags, [65, 98], [], 0, 0, 0, []⟩
  let n2 : Node := ⟨upper, upperFlags, if upper == 3 then [97] else [],
    if upper == 17 then [3] else [], 500, 1000, 0, []⟩
  let incoming : Node := ⟨if source == 5 then 3 else 4,19,if source == 5 then [70] else classRunes source,[],0,0,0,[]⟩
  let nodes : Array Entry := #[default, ⟨n1,0,false,false⟩, ⟨n2,0,false,false⟩,
    { node := { op := 3, runes := [109] } },
    { node := { op := 2, flags := 19 }, freeNext := 5 }, { node := { op := 7 } },
    { node := incoming }]
  ⟨⟨nodes, if free == 1 then 4 else 0, 6⟩, ([3,1,2] : List Nat).drop (3-count),
    BitVec.ofNat 16 flags, captures, 0, 0⟩

def main : IO Unit := runTuple fun row => do
  let count :: lower :: upper :: lowerFlags :: upperFlags :: source :: flags :: free :: captures ::
    r :: rFlags :: opCode :: repeatOp :: minimum :: maximum :: nested :: short :: raw :=
    row | throw (IO.userError "expected parser stack row")
  let s := fixture count.toNat lower.toNat upper.toNat lowerFlags.toNat upperFlags.toNat source.toNat
    flags.toNat free.toNat captures.toNat
  let maybe := maybeConcat s r (BitVec.ofNat 16 rFlags.toNat)
  let (pushed,pushID) := push s 6
  let (allocated,newID) := op s opCode.toNat
  let after := if short == 1 then [63,120,121] else [120,121]
  let before := [42,42] ++ after
  let last := if nested == 1 then [43,42,42] ++ after else []
  let (repeated,repeatedResult) := GoLean.Regexp.Syntax.ParserStack.repeatOp s repeatOp.toNat minimum maximum before after last
  let (modified, modifiedResult) := parsePerlFlags s ([40,63] ++ raw.map Int.toNat)
  return String.intercalate "|" [
    s!"{maybe.2};{trace maybe.1 0}", trace pushed pushID, trace (literal s r) 0,
    trace allocated newID, result repeatedResult ++ ";" ++ trace repeated 0,
    result modifiedResult ++ ";" ++ trace modified 0]
