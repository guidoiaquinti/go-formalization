import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerAccess

open GoLean.Go.Types.CheckerAccess

private def flag (value : Int) : Bool := value == 1

private def member : List Int → Option Member
  | [0, name, obj, index, type, embed, ptr] =>
    some ⟨name.toNat, obj.toNat, index.toNat,
      .field type.toNat (if embed == 0 then none else some (embed.toNat, flag ptr))⟩
  | [1, name, obj, index, ptr, ret, arg] =>
    some ⟨name.toNat, obj.toNat, index.toNat,
      .method (flag ptr) (if arg == 0 then [] else [arg.toNat]) ret.toNat⟩
  | _ => none

private def structs (fuel : Nat) (row : List Int) : Option (List NamedStruct)
  := match fuel, row with
     | _, [] => some []
     | fuel+1, id :: count :: rest => do
       let members ← (List.range count.toNat).mapM fun i => member ((rest.drop (7*i)).take 7)
       let next ← structs fuel (rest.drop (7*count.toNat))
       return ⟨id.toNat, members⟩ :: next
     | _, _ => none

private def constants : List Int → Option (List PackageConstant)
  | [] => some []
  | name :: obj :: type :: value :: rest => do
    let tail ← constants rest
    return ⟨name.toNat, obj.toNat, type.toNat, value⟩ :: tail
  | _ => none

private def sequence (values : List Nat) : String :=
  String.intercalate "," (values.map toString)

private def showSelection : Selection → String
  | .field obj type path ind addr => s!"field:{obj}:{type}:{sequence path}:{ind}:{addr}"
  | .method obj path ind expr args ret =>
    s!"method:{obj}:{sequence path}:{ind}:{expr}:{sequence args}:{ret}"
  | .constant obj ty n => s!"constant:{obj}:{ty}:{n}"
  | .failure label pos => s!"{label}@{pos}"

private def indexedBase (kind elem len addr : Int) : IndexedBase :=
  match kind with
  | 0 => .array elem.toNat len (flag addr)
  | 1 => .arrayPointer elem.toNat len
  | 2 => .slice elem.toNat
  | 3 => .string (if len < 0 then none else some len)
  | 4 => .map len.toNat elem.toNat
  | _ => .other

private def indexedKey (kind n : Int) : Key :=
  match kind with
  | 0 => .integer n
  | 1 => .dynamicInteger n.toNat
  | 2 => .fractional
  | 3 => .text
  | _ => .boolean

private def showIndex (r : IndexResult) : String :=
  let v := match r.result with
    | none => "invalid"
    | some (.variable, type) => s!"var:{type}"
    | some (.value, type) => s!"value:{type}"
    | some (.mapEntry, type) => s!"map:{type}"
  match r.diagnostic with
  | none => v
  | some (category, pos) => s!"{v}:{category}@{pos}"

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: kind :: root :: ptr :: addr :: name :: p :: q :: rest =>
    let some types := structs rest.length rest | throw (IO.userError "incomplete struct profile")
    let receiver := if kind == 0 then Receiver.structureValue root.toNat (flag ptr) (flag addr)
      else Receiver.structureType root.toNat (flag ptr)
    pure (showSelection (checkerSelector types receiver name.toNat p.toNat q.toNat))
  | 1 :: name :: p :: q :: rest =>
    let some values := constants rest | throw (IO.userError "incomplete package profile")
    pure (showSelection (checkerSelector [] (.package values) name.toNat p.toNat q.toNat))
  | [2, kind, elem, len, addr, key, n, p, q] =>
    pure (showIndex (checkerIndexExpr (indexedBase kind elem len addr) (indexedKey key n) p.toNat q.toNat))
  | _ => throw (IO.userError "incomplete checker access profile")
