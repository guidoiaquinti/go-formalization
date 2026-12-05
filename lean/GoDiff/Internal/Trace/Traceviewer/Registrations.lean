import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.Registrations

open GoLean.Internal.Trace.Traceviewer

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let id :: old :: rule :: resources :: tasks :: index :: bytes := row
    | throw (IO.userError "expected registration profile")
  let id ← wordInput 64 id
  let id := id.toNat.toUInt64
  let old ← wordInput 64 old
  let old := old.toNat.toUInt64
  let name := bytes.map Int.toNat
  let initial : EmitterRegistration := ⟨[7], some (fun _ => none),
    if resources = 0 then none else some (fun key => if key = old then some [1] else none),
    if tasks = 0 then none else some (fun key => if key = old then some ⟨[2], 7⟩ else none)⟩
  let filter := if rule = 0 then none else some (fun (key : UInt64) =>
    if rule = 3 then none else some ((key == id) && rule == 1))
  let configured := setResourceFilter (setResourceType initial name) filter
  let (rCode, called, registered) := registerResource configured id name
  let (tCode, registered) := registerTask registered id name index
  let resource := fun key => (registered.resources.bind (fun resources => resources key)).map render |>.getD "-"
  let task := fun key => (registered.tasks.bind (fun tasks => tasks key)).map
    (fun (entry : TaskEntry) => s!"{render entry.name}:{entry.sortIndex}") |>.getD "-"
  return s!"{render registered.resourceType}|{rCode}|{called}|{resource id}|{resource old}|{tCode}|{task id}|{task old}"
