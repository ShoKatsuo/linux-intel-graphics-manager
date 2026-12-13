// Package catalog records the validated reference set, not a claim of latest upstream versions.
package catalog

const (
	HWE               = "https://ci.deepin.com/repo/deepin/deepin-community/hwe-25/"
	MediaVersion      = "26.3.5"
	ComputeIGCVersion = "2.32.7"
	ComputeVersion    = "26.14.37833.4"
	LevelZeroVersion  = "1.36.0"
	MesaReference     = "26.1.6-1deepin2"
	VulkanReference   = "1.4.309.0-1"
)

var MesaPackages = []string{"libegl-mesa0", "libgbm1", "libgl1-mesa-dri", "libglx-mesa0", "mesa-libgallium", "mesa-vulkan-drivers", "mesa-va-drivers", "mesa-vdpau-drivers"}

type Artifact struct{ Name, URL, SHA256 string }
type Source struct{ Name, URL, SHA256, Extension string }

var Compute = []Artifact{
	{"intel-igc-core-2_2.32.7+21184_amd64.deb", "https://github.com/intel/intel-graphics-compiler/releases/download/v2.32.7/intel-igc-core-2_2.32.7+21184_amd64.deb", "64e5230788e3a31e611e8d815a141b1facb91e5f0ef239233ef3f0614bfe3fd6"},
	{"intel-igc-opencl-2_2.32.7+21184_amd64.deb", "https://github.com/intel/intel-graphics-compiler/releases/download/v2.32.7/intel-igc-opencl-2_2.32.7+21184_amd64.deb", "3c9bddbfe558279402bbeaabcf9c63b8de46b956b0ad9625415fd35dda53ad52"},
	{"intel-ocloc_26.14.37833.4-0_amd64.deb", "https://github.com/intel/compute-runtime/releases/download/26.14.37833.4/intel-ocloc_26.14.37833.4-0_amd64.deb", "7841a45b3e5fafeb97ab530eb872c1607a01723e4d6ae057d0255cd56e168cad"},
	{"intel-opencl-icd_26.14.37833.4-0_amd64.deb", "https://github.com/intel/compute-runtime/releases/download/26.14.37833.4/intel-opencl-icd_26.14.37833.4-0_amd64.deb", "2e15eeb4fe9c1bba467a655967373eec6a20dd04cc7159de53c359f17ab53e41"},
	{"libigdgmm12_22.9.0_amd64.deb", "https://github.com/intel/compute-runtime/releases/download/26.14.37833.4/libigdgmm12_22.9.0_amd64.deb", "9d712f71c18baee076de9961dda71e8089291e1bd0deb5d649ab5ba5de114f97"},
	{"libze-intel-gpu1_26.14.37833.4-0_amd64.deb", "https://github.com/intel/compute-runtime/releases/download/26.14.37833.4/libze-intel-gpu1_26.14.37833.4-0_amd64.deb", "34ce5791160d87ce6d54edb558a4030858ee1dad2afb067b9c5c58d4cde774c6"},
}
var LevelZero = Artifact{"libze1_1.36.0+u22.04_amd64.deb", "https://github.com/oneapi-src/level-zero/releases/download/v1.36.0/libze1_1.36.0+u22.04_amd64.deb", "bf1b5e53442cbc062ef1805da0bb5b67e730e779cec8e3a9092e12c734fc726c"}

var Media = []Source{
	{"gmm", "https://github.com/intel/gmmlib/archive/refs/tags/intel-gmmlib-22.10.2.tar.gz", "94d0038ef92bb65b86d08f004197c56f8d81f82f9ac7a25c202a88afd653a30b", ".tar.gz"},
	{"va", "https://github.com/intel/libva/releases/download/2.24.1/libva-2.24.1.tar.bz2", "eec6050b52876f229bd35e9df17cd31a06785e18e6f7990c445b584628483d67", ".tar.bz2"},
	{"media", "https://github.com/intel/media-driver/archive/refs/tags/intel-media-26.3.5.tar.gz", "76f41c06cefc91d57e0b7d366b7a91b8420ec77939326491795f9fb26afca7e7", ".tar.gz"},
}
