{
  perSystem = {
    mise,
    pkgs,
    ...
  }: let
    whisperCpp = mise.whisperCppFor mise.unstablePackages {};

    package = (pkgs.buildGoModule.override {go = mise.goPackage;}) rec {
      buildInputs = [whisperCpp];
      env = {
        CGO_CFLAGS = "-I${whisperCpp}/include";
        CGO_LDFLAGS = "-L${whisperCpp}/lib";
      };
      ldflags = [
        "-s"
        "-w"
        "-X github.com/derethil/mise/cmd.version=${version}"
      ];
      meta.mainProgram = "mise";
      nativeBuildInputs = [pkgs.makeWrapper];
      pname = "mise";
      postFixup = ''
        wrapProgram $out/bin/mise --prefix PATH : ${pkgs.lib.makeBinPath mise.runtimeDependencies}
      '';
      src = ../.;
      tags = ["whisper"];
      vendorHash = "sha256-FuIMznvHSFWqtFa28sTmYGkPYs1PxxlBHSGLETmyW1k=";
      version = "0.3.1";
    };
  in {
    packages = {
      default = package;
      mise = package;
    };
  };
}
