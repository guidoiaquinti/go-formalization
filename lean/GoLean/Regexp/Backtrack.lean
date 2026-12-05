import GoLean.Regexp.Match

namespace GoLean.Regexp.Backtrack

open Match (Compiled)
open Syntax.ProgramWalk (Inst matchRune)

private abbrev Visited := List (Nat × Nat)

private structure Job where
  pc : Nat
  pos : Nat
  captures : List Int

private def visit (p : Compiled) (input : List Nat) :
    Nat → List Job → Visited → Option (List Int) → Option (List Int) × Visited
  | fuel+1, job :: jobs, seen, best =>
    if seen.contains (job.pc, job.pos) then visit p input fuel jobs seen best
    else
      let i := p.code[job.pc]!
      let seen := (job.pc, job.pos) :: seen
      let (rune, width) := MachineMatch.readRune input job.pos
      let recur := fun next => visit p input fuel next seen best
      let advance := fun pos => recur (⟨i.out, pos, job.captures⟩ :: jobs)
      match i.op with
      | 0 | 1 => recur (⟨i.out, job.pos, job.captures⟩ :: ⟨i.arg, job.pos, job.captures⟩ :: jobs)
      | 2 => recur (⟨i.out, job.pos, job.captures.set i.arg job.pos⟩ :: jobs)
      | 3 =>
        if lazyFlagMatch (MachineMatch.previousRune input job.pos) rune (BitVec.ofNat 8 i.arg)
        then advance job.pos else recur jobs
      | 4 =>
        let updated := job.captures.set 1 job.pos
        let next := match best with
          | none => some updated
          | some old => if p.longest && (job.pos : Int) > old[1]! then some updated else best
        if !p.longest || job.captures.isEmpty || job.pos = input.length then (next, seen)
        else visit p input fuel jobs seen next
      | 6 => advance job.pos
      | 7 | 8 | 9 | 10 =>
        let accepts := if i.op = 7 then matchRune i rune
          else if i.op = 8 then i.runes[0]! == rune
          else i.op = 9 || rune != 10
        if width > 0 && accepts then advance (job.pos + width) else recur jobs
      | _ => recur jobs
  | _, _, seen, best => (best, seen)

private def tryAt (p : Compiled) (input : List Nat) (pc position count : Nat) (seen : Visited) :
    Option (List Int) × Visited :=
  let fuel := 3 * (p.code.size+1) * (input.length+1)
  let captures := (List.replicate count (-1 : Int)).set 0 position
  visit p input fuel [⟨pc, position, captures⟩] seen none

/-- Go 1.27.0 src/regexp/backtrack.go:138–301. Observe the best match for
one starting position on a fresh bit state. Jobs store capture snapshots and
visited instruction/position pairs directly. -/
def tryBacktrack (p : Compiled) (input : List Nat) (pc position count : Nat) :
    Option (List Int) :=
  (tryAt p input pc position count []).1

private def search (p : Compiled) (input : List Nat) (count : Nat) :
    Nat → Nat → Visited → Option (List Int)
  | fuel+1, pos, seen =>
    if pos > input.length then none else
      match tryAt p input p.start pos count seen with
      | (some captures, _) => some captures
      | (none, next) =>
        let (_, width) := MachineMatch.readRune input pos
        if width = 0 then none else search p input count fuel (pos+width) next
  | 0, _, _ => none

/-- Go 1.27.0 src/regexp/backtrack.go:305–366. Observe selected captures
appended to the destination. The unanchored search visits rune boundaries and
retains visited states while omitting literal-prefix skipping. -/
def backtrack (p : Compiled) (input : List Nat) (pos count : Nat)
    (dst : Option (List Int)) : Option (List Int) :=
  let found := if p.conditions = 255 || (p.conditions.testBit 2 && pos != 0) then none
    else if p.conditions.testBit 2 then tryBacktrack p input p.start pos count
    else search p input count (input.length+1) pos []
  found.bind fun caps => if caps.isEmpty then dst else some (dst.getD [] ++ caps)

theorem tryBacktrack_match (p : Compiled) (input : List Nat) (pc pos : Nat)
    (h : p.code[pc]!.op = 4) : tryBacktrack p input pc pos 0 = some [] := by
  simp [tryBacktrack, tryAt, visit, h, Nat.mul_succ]

theorem backtrack_impossible (p : Compiled) (input : List Nat) (pos count : Nat)
    (dst : Option (List Int)) (h : p.conditions = 255) :
    backtrack p input pos count dst = none := by simp [backtrack, h]

end GoLean.Regexp.Backtrack
