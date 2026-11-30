import GoLean.Encoding.Json.StackPointer
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json
open StackPointer

private def join (xs : List α) [ToString α] : String := String.intercalate "," (xs.map toString)
private def cap (v : Option Nat) : String := (v.map toString).getD "nil"
private def capOf (v : Int) : Option Nat := if v < 0 then none else some v.toNat

private def observe (result : Option CopiedPointer) : String :=
  (result.map fun p => s!"{join p.path}/{join p.names.ends}/{join p.names.unquoted}/{join p.remote}").getD "panic"

def main : IO Unit := runTuple fun row => do
  let op :: relative :: idx :: stackCap :: nameCap :: byteCap :: namespaceCap ::
    nStack :: nEnds :: nLocal :: last :: rest := row |
      throw (IO.userError "expected JSON pointer state")
  let stack ← (rest.take nStack.toNat).mapM (wordInput 64)
  let last ← wordInput 64 last
  let rest := rest.drop nStack.toNat
  let ends := rest.take nEnds.toNat
  let bytes ← (rest.drop nEnds.toNat).mapM fun b => (·.toNat) <$> wordInput 8 b
  let names : ObjectNameStack.Names :=
    ⟨ends,bytes.take nLocal.toNat,capOf nameCap,capOf byteCap⟩
  let remote := bytes.drop nLocal.toNat
  let s : State := ⟨⟨stack,last,capOf stackCap⟩,names,
    { active := List.replicate (min 3 namespaceCap.toNat) {},capacity := capOf namespaceCap }⟩
  match op with
  | 0 => return ((appendStackPointer s [112,0] relative).map join).getD "panic"
  | 1 | 2 =>
    let depth := if op == 1 then encoderStackDepth s else decoderStackDepth s
    let index := if op == 1 then encoderStackIndex s idx else decoderStackIndex s idx
    let path := if op == 1 then encoderStackPointer s remote else decoderStackPointer s remote
    let index := (index.map fun (k,n) => s!"{k}:{n}").getD "panic"
    return s!"{depth}|{index}|{observe path}"
  | 3 | 4 =>
    let path := if op == 3 then encoderAppendStackPointer s remote [112,0] relative
      else decoderAppendStackPointer s remote [112,0] relative
    return observe path
  | _ =>
    let result := stateReset s
    return s!"{result.machine.stack.length}:{result.machine.last.toNat}:{cap result.machine.capacity}|" ++
      s!"{join result.names.ends}:{join result.names.unquoted}:{cap result.names.endsCapacity}:{cap result.names.bytesCapacity}|" ++
      s!"{result.namespaces.active.length}:{cap result.namespaces.capacity}"
