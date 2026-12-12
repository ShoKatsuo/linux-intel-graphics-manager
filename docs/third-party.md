# Third-party software and licenses

The Apache-2.0 license applies to the original assistant and manager code only.
Driver software and system packages are obtained from their upstream sources;
this project does not grant rights over them or change their licenses.

- [Mesa](https://mesa3d.org/), [Deepin](https://www.deepin.org/): system packages from distribution repositories.
- [Intel Compute Runtime](https://github.com/intel/compute-runtime), [IGC](https://github.com/intel/intel-graphics-compiler): upstream binary packages.
- [Intel Media Driver](https://github.com/intel/media-driver), [GmmLib](https://github.com/intel/gmmlib), [LibVA](https://github.com/intel/libva): upstream source releases.
- [GTK](https://www.gtk.org/), [WebKitGTK](https://webkitgtk.org/): dynamically linked distribution libraries, not embedded in the DEB.
- [Go](https://go.dev/LICENSE): compiled runtime; its license and patent notices are included in the DEB.

The catalog is in `internal/catalog/catalog.go`. Before distributing prebuilt
third-party drivers, verify redistribution permissions, notices, any source
availability obligations, patents and codec terms for each exact artifact.
No official Intel artwork or trademark license is included.
