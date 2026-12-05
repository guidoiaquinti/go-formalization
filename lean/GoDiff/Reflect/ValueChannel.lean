import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueChannel

open GoLean.Reflect

private def report (r : ChannelResult) : String :=
  s!"{r.output}:{r.closed}:{String.intercalate "." (r.queue.map toString)}"

def main : IO Unit := runTuple fun row => do
  let [kind, cap, length, nil, closed, direction, hidden, payload, shape] := row
    | throw (IO.userError "expected Value channel profile")
  let s : ChannelState := ⟨kind.toNat,cap.toNat,(List.range length.toNat).map (·+1),
    nil == 1,closed == 1,direction.toNat,hidden == 1⟩
  let mode := payload.toNat
  return s!"{report (valueRecv s false)}|{report (valueTryRecv s)}|{report (valueSend s mode false)}|{report (valueTrySend s mode)}|{report (valueClose s)}|{report (selectChannel s mode shape.toNat)}"
