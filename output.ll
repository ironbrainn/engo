; ModuleID = 'EngoCompiler'
source_filename = "main.eng"
target triple = "x86_64-pc-windows-msvc"

define dso_local i32 @main() {
entry:
  %score = alloca i32, align 4
  store i32 0, ptr %score, align 4
  %ammo = alloca i32, align 4
  store i32 0, ptr %ammo, align 4
  ret i32 0
}
