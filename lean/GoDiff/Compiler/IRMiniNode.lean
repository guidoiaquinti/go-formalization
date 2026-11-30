import GoLean.Compiler.IRMiniNode
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRMiniNode

private def state (n : Metadata) : String := s!"{n.op},{n.pos},{n.esc.toNat},{n.bits.toNat}"

def main : IO Unit := runTuple fun row => do
  let [op,pos,esc,bits,nextPos,nextEsc,nextTypecheck,walk] := row |
    throw (IO.userError "expected miniNode metadata")
  let n : Metadata := ⟨op.toNat,pos.toNat,← wordInput 16 esc,← wordInput 8 bits⟩
  let x ← wordInput 16 nextEsc
  let tc ← wordInput 8 nextTypecheck
  return String.intercalate "|" [toString (nodeOp n),toString (nodePos n),state (nodeSetPos n nextPos.toNat),
    toString (nodeEsc n).toNat,state (nodeSetEsc n x),toString (nodeTypecheck n),
    state (nodeSetTypecheck n tc),toString (nodeWalked n),state (nodeSetWalked n (walk != 0)),
    toString (nodeInit n).length,toString (nodeType n).isNone,toString (nodeSym n).isNone]
