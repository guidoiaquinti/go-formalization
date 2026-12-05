namespace GoLean.Internal.Trace.Traceviewer

structure ProfileFrame where
  pc : UInt64
  file : String
  functionName : String
  line : UInt64

structure ProfileRecord where
  frames : List ProfileFrame
  count : UInt64
  time : Int

structure ProfileFunction where
  id : Nat
  file : String
  name : String

structure ProfileLocation where
  id : Nat
  address : UInt64
  functionId : Nat
  line : Int

structure ProfileSample where
  count : Int
  time : Int
  locations : List Nat

structure TraceProfile where
  period : Nat := 1
  periodType : String × String := ("trace", "count")
  sampleTypes : List (String × String) := [("contentions", "count"), ("delay", "nanoseconds")]
  functions : List ProfileFunction := []
  locations : List ProfileLocation := []
  samples : List ProfileSample := []

private def internFrame (profile : TraceProfile) (frame : ProfileFrame) : TraceProfile × Nat :=
  match profile.locations.find? (fun loc => loc.address == frame.pc) with
  | some loc => (profile, loc.id)
  | none =>
    let key := frame.file ++ frame.functionName
    let (functions, fn) :=
      match profile.functions.find? (fun fn => (fn.file ++ fn.name) == key) with
      | some fn => (profile.functions, fn.id)
      | none =>
        let id := profile.functions.length + 1
        (profile.functions ++ [⟨id, frame.file, frame.functionName⟩], id)
    let id := profile.locations.length + 1
    let location := ProfileLocation.mk id frame.pc fn (BitVec.ofNat 64 frame.line.toNat).toInt
    ({ profile with functions, locations := profile.locations ++ [location] }, id)

/-- Go 1.27.0, src/internal/trace/traceviewer/pprof.go:91–139. -/
def buildProfile (records : List ProfileRecord) : TraceProfile :=
  records.foldl (fun profile record =>
    let (profile, ids) := record.frames.foldl (fun (profile, ids) frame =>
      let (updated, id) := internFrame profile frame
      (updated, ids ++ [id])) (profile, [])
    let sample := ProfileSample.mk (BitVec.ofNat 64 record.count.toNat).toInt record.time ids
    { profile with samples := profile.samples ++ [sample] }) {}

theorem buildProfile_empty :
    (buildProfile []).periodType = ("trace", "count") ∧
    (buildProfile []).sampleTypes = [("contentions", "count"), ("delay", "nanoseconds")] ∧
    (buildProfile []).samples = [] := by
  decide

theorem buildProfile_emptyStack (count : UInt64) (time : Int) :
    (buildProfile [⟨[], count, time⟩]).samples =
      [⟨(BitVec.ofNat 64 count.toNat).toInt, time, []⟩] := rfl

end GoLean.Internal.Trace.Traceviewer
