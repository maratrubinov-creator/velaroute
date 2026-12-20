fn main(){
 println!("cargo::rerun-if-changed=velaroute.ico");
 println!("cargo::rerun-if-changed=app.rc");
 let out=std::path::PathBuf::from(std::env::var_os("OUT_DIR").unwrap()).join("app.res");
 let rc=std::process::Command::new("pwsh.exe").args(["-NoProfile","-NonInteractive","-Command",
 r#"(Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\rc.exe" | Sort-Object FullName -Descending | Select-Object -First 1).FullName"#]).output().unwrap();
 let path=String::from_utf8(rc.stdout).unwrap();
 let result=std::process::Command::new(path.trim()).args(["/nologo","/fo"]).arg(&out).arg("app.rc").status().expect("Windows SDK rc.exe required");
 assert!(result.success(),"Icon compilation failed");
 println!("cargo::rustc-link-arg={}",out.display());
 println!("cargo::rustc-link-arg=/MANIFEST:EMBED");
 println!("cargo::rustc-link-arg=/MANIFESTUAC:level='requireAdministrator' uiAccess='false'");
}
