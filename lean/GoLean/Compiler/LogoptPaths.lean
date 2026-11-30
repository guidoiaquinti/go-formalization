import GoLean.Compiler.LogoptMetadata
import GoLean.Net.Url.Serialize

namespace GoLean.Compiler.LogoptPaths

open GoLean.Compiler.LogoptMetadata
open GoLean.Net.Url

private def literal (s : String) : URLBytes :=
  s.toUTF8.data.toList.map UInt8.toBitVec

def fixSlash (windows : Bool) (path : URLBytes) : URLBytes :=
  if windows then path.map (fun b => if b == 92 then 47 else b) else path

def uprootedPath (root filename : URLBytes) : URLBytes :=
  if filename.isEmpty then literal "__unnamed__"
  else if !root.isEmpty && filename.take 8 == literal "$GOROOT/" then
    root ++ filename.drop 7
  else filename

def uriIfy (windows : Bool) (filename : URLBytes) : URLBytes :=
  (urlString (some {scheme := literal "file", path := ⟨fixSlash windows filename,[]⟩})).getD []

private def latinLetter (b : Nat) : Bool :=
  (65 ≤ b && b ≤ 90) || (97 ≤ b && b ≤ 122) || [170,181,186].contains b ||
  (192 ≤ b && b ≤ 214) || (216 ≤ b && b ≤ 246) || (248 ≤ b && b ≤ 255)

def isWindowsDriveURIPath (uri : URLBytes) : Bool :=
  match uri with
  | 47 :: letter :: 58 :: _ :: _ => latinLetter letter.toNat
  | _ => false

structure SourcePoint where
  path : URLBytes
  position : LogPosition

structure DiagnosticLocation where
  uri : URLBytes
  range : (Nat × Nat) × (Nat × Nat)
  deriving DecidableEq

structure DiagnosticRelated where
  location : DiagnosticLocation
  message : URLBytes
  deriving DecidableEq

def newLocation (windows : Bool) (root : URLBytes) (p q : SourcePoint) : DiagnosticLocation :=
  ⟨uriIfy windows (uprootedPath root p.path), newRange p.position q.position⟩

def appendInlinedPos (windows : Bool) (root : URLBytes)
    (positions ends : List SourcePoint) (prior : List DiagnosticRelated) :
    List DiagnosticRelated :=
  prior ++ List.zipWith (fun p q => ⟨newLocation windows root p q, literal "inlineLoc"⟩)
    (positions.drop 1) (ends.drop 1)

theorem fixSlash_backslash : fixSlash true [67,58,92,97] = [67,58,47,97] := rfl
theorem uprootedPath_empty (root : URLBytes) : uprootedPath root [] = literal "__unnamed__" := rfl
theorem uriIfy_empty : uriIfy false [] = literal "file:" := rfl
theorem isWindowsDriveURIPath_short : isWindowsDriveURIPath [47,67,58] = false := rfl
theorem newLocation_range (windows : Bool) (root : URLBytes) (p q : SourcePoint) :
    (newLocation windows root p q).range = newRange p.position q.position := rfl
theorem appendInlinedPos_single (windows : Bool) (root : URLBytes) (p q : SourcePoint)
    (prior : List DiagnosticRelated) : appendInlinedPos windows root [p] [q] prior = prior := by
  simp [appendInlinedPos]

end GoLean.Compiler.LogoptPaths
