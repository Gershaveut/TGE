{ pkgs ? import <nixpkgs> {} }:
# run nix-shell to initialize the environment
  pkgs.mkShell {
    # nativeBuildInputs is usually what you want -- tools you need to run
    nativeBuildInputs = with pkgs.buildPackages; [ libX11 libXcursor libXrandr libXinerama libXi libXext libGL libXxf86vm ];
  
    shellHook = "EBITENGINE_LIBGL=\"${pkgs.libGL}/lib/libGL.so\"; export EBITENGINE_LIBGL; EBITENGINE_LIBGLESv2=\"${pkgs.libGL}/lib/libGLESv2.so\"; export EBITENGINE_LIBGLESv2; export LD_LIBRARY_PATH=\"${pkgs.libGL}/lib:${pkgs.libX11}/lib:$LD_LIBRARY_PATH\";";
 }