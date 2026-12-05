namespace GoLean.Internal.Trace.Traceviewer

structure StackInputFrame where
  pc : UInt64
  name : String
  line : Int

structure StackFrameRecord where
  id : Int
  parent : Int
  name : String

structure FrameTreeState where
  next : Int
  edges : List (Int × UInt64 × Int)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:691–713.
The prefix tree is represented by parent, PC and child edges. The input
is in root-to-leaf order after the caller reverses the stack. -/
private def addBranch : List StackInputFrame → FrameTreeState → Int →
    FrameTreeState × Int × List StackFrameRecord
  | [], state, parent => (state, parent, [])
  | frame :: tail, state, parent =>
    match state.edges.find? (fun edge => edge.1 == parent && edge.2.1 == frame.pc) with
    | some edge => addBranch tail state edge.2.2
    | none =>
      let id := state.next + 1
      let record := StackFrameRecord.mk id parent s!"{frame.name}:{frame.line}"
      let (updated, leaf, children) := addBranch tail
        ⟨id, (parent, frame.pc, id) :: state.edges⟩ id
      (updated, leaf, record :: children)

def buildBranch (state : FrameTreeState) (parent : Int) (stack : List StackInputFrame) :
    FrameTreeState × Int × List StackFrameRecord :=
  addBranch stack.reverse state parent

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:686–688. -/
def stack (state : FrameTreeState) (frames : List StackInputFrame) :
    FrameTreeState × Int × List StackFrameRecord :=
  buildBranch state 0 frames

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:269–279.
Fuel bounds walks through finite acyclic parent links. -/
def walkStackFrames (lookup : String → Option Int) : Nat → Int → List Int
  | 0, _ => []
  | n + 1, id =>
    if id = 0 then []
    else match lookup (toString id) with
      | none => []
      | some parent => id :: walkStackFrames lookup n parent

theorem buildBranch_empty (state : FrameTreeState) (parent : Int) :
    buildBranch state parent [] = (state, parent, []) := rfl

theorem stack_root (state : FrameTreeState) (frames : List StackInputFrame) :
    stack state frames = buildBranch state 0 frames := rfl

theorem walkStackFrames_missing (lookup : String → Option Int) (fuel : Nat) (id : Int)
    (missing : lookup (toString id) = none) : walkStackFrames lookup fuel id = [] := by
  cases fuel with
  | zero => rfl
  | succ n => simp only [walkStackFrames, missing, ite_self]

end GoLean.Internal.Trace.Traceviewer
