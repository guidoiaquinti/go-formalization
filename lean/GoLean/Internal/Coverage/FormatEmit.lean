import GoLean.Internal.Coverage.FormatState
import GoLean.Internal.Coverage.Definitions

namespace GoLean.Internal.Coverage.Cformat

private def packageName (name : Nat) : String := if name = 0 then "" else s!"p{name}"

private def selected (state : Formatter) (names : List Nat) : List (Nat × Package) :=
  let ids := if names.isEmpty then state.packages.map Prod.fst else names
  (ids.mergeSort (fun a b => decide (a ≤ b))).filterMap fun name =>
    state.packages.find? fun entry => entry.1 == name

private def units (pkg : Package) := sortUnits pkg.functions pkg.counters

private def fileOf (pkg : Package) (unit : UnitKey) : Nat :=
  ((pkg.functions[unit.functionID]?).map FunctionKey.file).getD 0

def emitTextual (state : Formatter) (names : List Nat) : Option String :=
  if state.mode = 0 then none
  else
    let lines := (selected state names).flatMap fun (_, pkg) =>
      (units pkg).map fun (u, n) =>
        s!"{fileOf pkg u}:{u.startLine}.{u.startColumn},{u.endLine}.{u.endColumn} {u.statements} {n.toNat}\n"
    some (s!"mode: {GoLean.Internal.Coverage.counterModeString state.mode}\n" ++ String.join lines)

private def percentage (covered total : Nat) : String :=
  let value := (100.0 * (UInt64.ofNat covered).toFloat) / (UInt64.ofNat (max 1 total)).toFloat
  let bits := value.toBits.toNat
  let exponent : Nat := bits / 2^52 % 2048
  if bits = 0 then "0.0%"
  else
    let fraction := bits % 2^52
    let significand := if exponent = 0 then fraction else fraction + 2^52
    let power := Int.ofNat (max exponent 1) - 1075
    let numerator := 10 * significand * 2^power.toNat
    let denominator := 2^(-power).toNat
    let base := numerator / denominator
    let remainder := numerator % denominator
    let increment := if 2*remainder > denominator ||
        (2*remainder == denominator && base % 2 == 1) then 1 else 0
    let rounded := base + increment
    s!"{rounded / 10}.{rounded % 10}%"

private def count (units : List (UnitKey × BitVec 32)) : Nat × Nat :=
  units.foldl (fun (covered, total) (unit, hits) =>
    (covered + (if hits = 0 then 0 else unit.statements), total + unit.statements)) (0, 0)

private def report (covered total : Nat) (suffix : String) (noteEmpty : Bool) : String :=
  if total = 0 then
    if noteEmpty then "coverage: [no statements]\n" else ""
  else s!"coverage: {percentage covered total} of statements{suffix}\n"

def emitPercent (state : Formatter) (names : List Nat) (suffix : String)
    (noteEmpty aggregate : Bool) : String :=
  let packages := selected state names
  if aggregate then
    let totals := count (packages.flatMap fun (_, pkg) => pkg.counters)
    report totals.1 totals.2 suffix noteEmpty
  else
    String.join (packages.map fun (name, pkg) =>
      let totals := count pkg.counters
      s!"\t{packageName name}\t\t" ++ report totals.1 totals.2 suffix noteEmpty)

private def functionsOf (pkg : Package) : List (UnitKey × BitVec 32) → List String
  | [] => []
  | first :: rest =>
    let f := (pkg.functions[first.1.functionID]?).getD ⟨0, 0, false⟩
    let same := fun (entry : UnitKey × BitVec 32) =>
      (pkg.functions[entry.1.functionID]?).any (·.name == f.name)
    let group := first :: rest.takeWhile same
    let totals := count group
    let here := if f.literal then [] else [s!"{f.file}:{first.1.startLine}: {f.name} {percentage totals.1 totals.2}"]
    here ++ functionsOf pkg (rest.dropWhile same)
termination_by remaining => remaining.length
decreasing_by
  simp_wf
  rw [List.dropWhile_eq_drop_findIdx_not, List.length_drop]
  omega

/-- The fields printed by the function report. Its tabwriter layout is
orthogonal to the totals and function rows. -/
def emitFuncs (state : Formatter) : Option (List String) :=
  if state.mode = 0 then none
  else
    let packages := (selected state []).map Prod.snd
    let totals := count (packages.flatMap Package.counters)
    some ((packages.flatMap fun pkg => functionsOf pkg (units pkg)) ++
      [s!"total (statements) {percentage totals.1 totals.2}"])

theorem emitTextual_invalid (state : Formatter) (names : List Nat) (h : state.mode = 0) :
    emitTextual state names = none := by simp [emitTextual, h]

theorem emitPercent_empty (mode : Nat) (suffix : String) :
    emitPercent (newFormatter mode) [] suffix true true = "coverage: [no statements]\n" := by
  simp [emitPercent, selected, newFormatter, count, report]

theorem emitFuncs_invalid (state : Formatter) (h : state.mode = 0) :
    emitFuncs state = none := by simp [emitFuncs, h]

end GoLean.Internal.Coverage.Cformat
