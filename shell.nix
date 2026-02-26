{pkgs ? import <nixpkgs> {}}:
pkgs.mkShell {
  buildInputs = with pkgs; [
    tesseract
    leptonica
    pkg-config
    gcc
  ];
}
