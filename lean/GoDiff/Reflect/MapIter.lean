import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MapIter

open GoLean.Reflect.MapIter

private def pairs : List Int → List Entry
  | k :: v :: rest => (k.toNat, v.toNat) :: pairs rest
  | _ => []

private def render (result : Except Nat Nat) : String :=
  match result with
  | .ok n => toString n
  | .error e => s!"e{e}"

private def renderNext (result : Except Nat Bool) : String :=
  render (result.map fun b => if b then 1 else 0)

private def peek (iter : Iterator) : String :=
  render (key iter) ++ "," ++ render (value iter)

private def drain : Nat → Iterator → List Entry × Iterator
  | 0, iter => ([], iter)
  | fuel+1, iter =>
    let (step, iter) := next iter
    match step, key iter, value iter with
    | .ok true, .ok k, .ok v =>
      let (tail, finish) := drain fuel iter
      ((k, v) :: tail, finish)
    | _, _, _ => ([], iter)

private def cycle (iter : Iterator) (entries : List Entry) : String × Iterator :=
  let iter := (reset iter (.map entries)).2
  let (rows, finish) := drain (entries.length+1) iter
  let sorted := rows.mergeSort (fun a b => a.1 ≤ b.1)
  let summary := String.intercalate "," (sorted.map fun (k, v) => s!"{k}:{v}")
  (s!"{peek iter}[{summary}]{peek finish},{renderNext (next finish).1}", finish)

def main : IO Unit := runTuple fun row => do
  let length :: rest := row | throw (IO.userError "expected map fixture")
  let a := pairs (rest.take (2*length.toNat))
  let b := pairs (rest.drop (2*length.toNat))
  let detached : Iterator := ⟨none, .fresh⟩
  let (first, it) := cycle detached a
  let (second, it) := cycle it a
  let (third, it) := cycle it b
  let (wrong, unchanged) := reset it .other
  let cleared := (reset unchanged .zero).2
  return s!"{peek detached},{renderNext (next detached).1} {first} {second} {third} e{wrong},{peek unchanged} {peek cleared},{renderNext (next cleared).1}"
