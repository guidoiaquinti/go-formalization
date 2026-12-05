import GoLean.Go.Types.TypeWriterInternals

namespace GoLean.Go.Types.TypeWriterTypes

open TypeWriters (Shape typeString)
open TypeWriterInternals (typeWriterSignature typeWriterTuple)

inductive Terms where
  | universal
  | empty
  | finite (terms : List (Bool × String))

/-- The hasher's method strings and term type hashes are supplied separately.
Universal comparable-only sets have no term text. -/
def typeWriterTypeSet (methods : List String) (terms : Terms) : String :=
  let leading := String.intercalate ";" methods
  match terms with
  | .universal => leading
  | .empty => leading ++ "∅"
  | .finite pairs =>
    let hashes := (pairs.map fun (tilde,t) => (if tilde then "~" else "") ++ t).mergeSort (· ≤ ·)
    leading ++ (if methods.isEmpty then "" else ";") ++ String.intercalate "|" hashes

inductive TypeView where
  | ordinary (shape : Shape)
  | nilType
  | unsafePointer
  | union (terms : List (Bool × Shape))
  | tuple (items : List (String × Shape))
  | interfaceParts (members : List String)
  | hashedInterface (methods : List String) (terms : Terms)

def typeWriterTyp (mode : Nat) : TypeView → String
  | .ordinary shape => typeString mode shape
  | .nilType => "<nil>"
  | .unsafePointer =>
    if mode == 2 then "Pointer" else if mode == 4 then "U.Pointer" else "unsafe.Pointer"
  | .union terms =>
    String.intercalate " | " (terms.map fun (tilde,t) =>
      (if tilde then "~" else "") ++ typeString mode t)
  | .tuple items => typeWriterTuple mode true false items
  | .interfaceParts members => "interface{" ++ String.intercalate "; " members ++ "}"
  | .hashedInterface methods terms => "interface{" ++ typeWriterTypeSet methods terms ++ "}"

theorem typeWriterTyp_union :
    typeWriterTyp 2 (.union [(true,.basic "int"),(false,.named 1 "N")]) = "~int | N" := rfl
theorem typeWriterTypeSet_empty :
    typeWriterTypeSet [] .empty = "∅" := rfl

end GoLean.Go.Types.TypeWriterTypes
