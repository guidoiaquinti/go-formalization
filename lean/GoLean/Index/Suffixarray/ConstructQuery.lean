import GoLean.Index.Suffixarray.Lookup
import Init.Data.List.Sort.Basic

namespace GoLean.Index.Suffixarray

private def suffixOrder : List (BitVec 8) → List Nat
  | [] => []
  | [_] => [0]
  | raw =>
    (List.range raw.length).mergeSort (fun a b =>
      (raw.drop a).lex (raw.drop b) (fun x y => decide (x.toNat < y.toNat)))

def text32 (raw : List (BitVec 8)) : List (BitVec 32) :=
  (suffixOrder raw).map (BitVec.ofNat 32)

def text64 (raw : List (BitVec 8)) : List (BitVec 64) :=
  (suffixOrder raw).map (BitVec.ofNat 64)

def newIndex (data : View (BitVec 8)) (max32 : Int) : IndexState :=
  let raw := (data.backing.getD []).take data.length
  let suffixes :=
    if Int.ofNat raw.length ≤ max32 then ⟨⟨some (text32 raw),raw.length⟩,⟨none,0⟩⟩
    else ⟨⟨none,0⟩,⟨some (text64 raw),raw.length⟩⟩
  ⟨data,suffixes⟩

inductive QueryPattern
  | runs | literal (bytes : List (BitVec 8)) | aRun

private abbrev Match := Nat × Nat

private def inRun (b : BitVec 8) : Bool := b == 97 || b == 98

private def unprefixed : Nat → Nat → Nat → List (BitVec 8) → List Match
  | 0, _, _, _ | _, 0, _, _ | _, _, _, [] => []
  | fuel+1, limit+1, i, h :: t =>
    if inRun h then
      let n := 1 + (t.takeWhile inRun).length
      (i,i+n) :: unprefixed fuel limit (i+n) (t.drop (n-1))
    else unprefixed fuel (limit+1) (i+1) t

private def collect (raw : List (BitVec 8)) (pattern : QueryPattern) :
    Nat → Nat → List Nat → List Match
  | 0, _, _ | _, _, [] => []
  | budget+1, prev, i :: rest =>
    let length :=
      match pattern with
      | .literal lit => lit.length
      | .aRun => (raw.drop i |>.takeWhile inRun).length
      | .runs => 0
    let minimum := match pattern with | .aRun => 2 | _ => 1
    if i < prev || length < minimum then collect raw pattern (budget+1) prev rest
    else (i,i+length) :: collect raw pattern budget (i+length) rest

private def prefixed (width : Nat) (index : IndexState) (pattern : QueryPattern)
    (prefixBytes : List (BitVec 8)) (limit : Int) : Nat → Int → List Match
  | 0, _ => []
  | fuel+1, requested =>
    let candidates := ((indexLookup width (some index) prefixBytes requested).toOption.join).getD []
    let raw := (index.data.backing.getD []).take index.data.length
    let ordered := (candidates.map Int.toNat).mergeSort (· ≤ ·)
    let quota := if limit < 0 then index.data.length else limit.toNat
    let selected := collect raw pattern quota 0 ordered
    if Int.ofNat selected.length ≥ limit || Int.ofNat candidates.length != requested then selected
    else prefixed width index pattern prefixBytes limit fuel (requested+2*(limit-selected.length))

def indexFindAllIndex (width : Nat) (index : IndexState) (pattern : QueryPattern) (limit : Int) :
    Option (List Match) :=
  if limit == 0 then none else
  let raw := (index.data.backing.getD []).take index.data.length
  let quota := if limit < 0 then raw.length else limit.toNat
  let pairs := match pattern with
    | .runs => unprefixed raw.length quota 0 raw
    | .literal lit => prefixed width index pattern lit limit (raw.length+1) limit
    | .aRun => prefixed width index pattern [97] limit (raw.length+1) limit
  if pairs.isEmpty then none else some pairs

theorem text32_single (b : BitVec 8) : text32 [b] = [0] := rfl
theorem text64_single (b : BitVec 8) : text64 [b] = [0] := rfl
theorem newIndex_data (data : View (BitVec 8)) (threshold : Int) :
    (newIndex data threshold).data = data := rfl
theorem indexFindAllIndex_zero (width : Nat) (x : IndexState) (p : QueryPattern) :
    indexFindAllIndex width x p 0 = none := rfl

end GoLean.Index.Suffixarray
