# Chocolatey package: coldplunge-calc

Source of the [coldplunge-calc](https://community.chocolatey.org/packages/coldplunge-calc) package. It is a portable package: `tools/coldplunge-calc.exe` is embedded and Chocolatey puts a shim for it on the PATH, so there is no install script.

To build it, put the release build of `coldplunge-calc.exe` (see `tools/VERIFICATION.txt`) into `tools/` and run `choco pack` here, or on Linux `python3 build_nupkg.py <exe> <out dir>`.
