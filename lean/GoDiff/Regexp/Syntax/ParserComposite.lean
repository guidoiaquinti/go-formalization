import GoLean.Regexp.Syntax.ParserComposite
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.ParserComposite
open GoLean.Regexp.Syntax.ParserStack (State node Bytes)
open GoLean.Regexp.Syntax.ParserLeading (Entry)
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def nums (data : List Int) : String := String.intercalate "," (data.map toString)

private def decode : Nat → List Int → List Entry
  | 0, _ => []
  | count+1, op :: flags :: minimum :: maximum :: capture :: link ::
      nr :: nc :: nn :: raw =>
    let runes := raw.take nr.toNat
    let raw := raw.drop nr.toNat
    let children := raw.take nc.toNat
    let raw := raw.drop nc.toNat
    let name := (raw.take nn.toNat).map Int.toNat
    let n : Node := ⟨op.toNat,flags.toNat,runes,children,minimum,maximum,capture,name⟩
    ⟨n,link.toNat,false,false⟩ :: decode count (raw.drop nn.toNat)
  | _, _ => []

private def tree (s : State) : Nat → Nat → String
  | 0, _ => "depth"
  | fuel+1, id =>
    let n := node s id
    let sub := String.intercalate "," (n.children.map (tree s fuel ∘ Int.toNat))
    let label := nums (n.name.map Int.ofNat)
    s!"{n.op},{n.flags},{n.capture},{n.minimum},{n.maximum}/{nums n.runes}/{label}({sub})"

private def free (s : State) (count : Nat) : Nat → Nat → List Int
  | 0, _ => []
  | fuel+1, id =>
    if id == 0 then []
    else (if id ≤ count then Int.ofNat id else -1) ::
      free s count fuel s.pool.nodes[id]!.freeNext

private def trace (s : State) (count : Nat) (out : List Nat) : String :=
  let encode := fun ids => String.intercalate ":" (ids.map (tree s (s.pool.nodes.size+1)))
  s!"{s.flags.toNat},{s.runeCount},{s.repeats},{s.pool.allocations};{nums (free s count (s.pool.nodes.size+1) s.pool.free)};{encode s.stack};{encode out}"

def main : IO Unit := runTuple fun row => do
  let flags :: freeID :: rootCount :: stackCount :: op :: count :: wholeLen :: raw := row
    | throw (IO.userError "expected parser composite row")
  let roots := (raw.take rootCount.toNat).map Int.toNat
  let raw := raw.drop rootCount.toNat
  let stack := (raw.take stackCount.toNat).map Int.toNat
  let raw := raw.drop stackCount.toNat
  let whole := (raw.take wholeLen.toNat).map Int.toNat
  let entries := default :: decode count.toNat (raw.drop wholeLen.toNat)
  let state : State := ⟨⟨entries.toArray,freeID.toNat,count.toNat⟩,stack,
    BitVec.ofNat 16 flags.toNat,0,0,0⟩
  let (collapsed, newId) := collapse state roots op.toNat
  let (factored, outputs) := factor state roots
  let (concatenated, cat) := concat state
  let (alternated, alt) := alternate state
  let barred := parseVerticalBar state
  let (parsed, issue) := parseRightParen state whole
  let status := match issue with | none => "" | some (code, expr) => code ++ ":" ++ nums (expr.map Int.ofNat)
  return String.intercalate "|" [trace collapsed count.toNat [newId], trace factored count.toNat outputs,
    trace concatenated count.toNat [cat], trace alternated count.toNat [alt], trace barred count.toNat [],
    status ++ ";" ++ trace parsed count.toNat []]
