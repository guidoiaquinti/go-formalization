import GoLean.Compiler.BlockHeap
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.BlockHeap

private def wire (values : List Nat) : String :=
  String.intercalate "," (values.map toString)

def main : IO Unit := runTuple fun row => do
  let left :: right :: extra :: spare :: a :: b :: c :: d :: rest := row |
    throw (IO.userError "expected block heap metadata")
  let h : HeapView := ⟨rest.map Int.toNat, [a,b,c,d], rest.length+spare.toNat⟩
  let pushed := heapPush h extra.toNat
  let pop := match heapPop h with
    | none => "-"
    | some (last,values) => s!"{last}:{wire values}"
  return s!"{heapLen h}|{(heapLess h left.toNat right.toNat).map toString |>.getD "-"}|{(heapSwap h left.toNat right.toNat).map wire |>.getD "-"}|{wire pushed.1}:{pushed.2}|{pop}"
