// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "libtcl9.0.so"
	tkBin  = "libtcl9tk9.0.so"
)

var moreDLLs = []*dllInfo{
	{"libtcl9tkimg2.0.1.so", "Tkimg_Init"},
	{"libtcl9jpegtcl9.6.0.so", "Jpegtcl_Init"},
	{"libtcl9tkimgjpeg2.0.1.so", "Tkimgjpeg_Init"},
	{"libtcl9tkimgbmp2.0.1.so", "Tkimgbmp_Init"},
	{"libtcl9tkimgico2.0.1.so", "Tkimgico_Init"},
	{"libtcl9tkimgpcx2.0.1.so", "Tkimgpcx_Init"},
	{"libtcl9tkimgxpm2.0.1.so", "Tkimgxpm_Init"},
	{"libtcl9zlibtcl1.3.1.so", "Zlibtcl_Init"},
	{"libtcl9pngtcl1.6.44.so", "Pngtcl_Init"},
	{"libtcl9tkimgpng2.0.1.so", "Tkimgpng_Init"},
	{"libtcl9tkimgppm2.0.1.so", "Tkimgppm_Init"},
	{"libtcl9tkimgtga2.0.1.so", "Tkimgtga_Init"},
	{"libtcl9tifftcl4.7.0.so", "Tifftcl_Init"},
	{"libtcl9tkimgtiff2.0.1.so", "Tkimgtiff_Init"},
	{"libtcl9tkimgxbm2.0.1.so", "Tkimgxbm_Init"},
}

//go:embed embed/freebsd/arm64/lib.zip
var libZip []byte

//go:embed embed/freebsd/arm64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.so":               "86037398caba1746f55630b8a20ca77cb619bde4fcf4fdef3f7d4e5590d8c40f",
	"libtcl9jpegtcl9.6.0.so":     "532a93cf08c34363960d6a76ca72c1469dbb66147618526cbc5271805ef5f120",
	"libtcl9pngtcl1.6.44.so":     "5415acd826ad4994dfc2206f59dc663b8680ca25d3ce3f3c912e6acc7d2e12a7",
	"libtcl9tifftcl4.7.0.so":     "0e19277b757208961e09b1baacdf52165360e59f498058e70a1edcfb3f5d0d37",
	"libtcl9tk9.0.so":            "21cfa62145be198474acf9347df04cf369813f56899d7c5c445dc8d5198da4e5",
	"libtcl9tkimg2.0.1.so":       "faa2ab8f52e22914c0ea487eae3c4d1c7e5e8c03d33ba5813b25f6353180452c",
	"libtcl9tkimgbmp2.0.1.so":    "952a8b98bded93b5f8cd7a86e3ebdd870e2be0f814761ed41bb55d90d3fde151",
	"libtcl9tkimgdted2.0.1.so":   "350e27b78f297646af044cce65d46f3798190f3300d68b4aab8d19810ce31fb0",
	"libtcl9tkimgflir2.0.1.so":   "d6484b68f5694ace44e6b0e84f3ec915396a96a605a1a62224d80d422524f421",
	"libtcl9tkimggif2.0.1.so":    "189f30d4464bba0c713d06b9889227cbf0f4ea4f9536c07635684c4e6658865e",
	"libtcl9tkimgico2.0.1.so":    "56ef18a94e46c6e2a1facf3529f748f616da68bce22adf8cb26e01836e8cfd4e",
	"libtcl9tkimgjpeg2.0.1.so":   "7ec0ad577648db9b8f38a6e1a0cbd25c5e34503a57a7ea7a36355f0e358dfad0",
	"libtcl9tkimgpcx2.0.1.so":    "6c3f66514131c7528bb7c4fbd4209a1126dd82611f18c443e593028e94175bd7",
	"libtcl9tkimgpixmap2.0.1.so": "094cf1c1404bf1cadbabe5e0524b3ab909baed6dfeb2376e5eb7373917b9a7ac",
	"libtcl9tkimgpng2.0.1.so":    "ddb1c97e6b703af31a305f3487454257237083dcf9395da06b8886448fa95693",
	"libtcl9tkimgppm2.0.1.so":    "9bd64851812783af43ca500b01068e4ebc35a1cf9a23e30d4da48ab9a7e4e6be",
	"libtcl9tkimgps2.0.1.so":     "14946c52c5612c8de3001fccf74ad44ea8458f47cb22ac58832a108bb4cefc27",
	"libtcl9tkimgraw2.0.1.so":    "08382bd4d9043db718548076b6a719cc68ac6ca2e1154bd5bc426a4ae18f735b",
	"libtcl9tkimgsgi2.0.1.so":    "9c3a2446287c811722b7be42171841b2b85cfbf25131e74cadd89b03dcbee3eb",
	"libtcl9tkimgsun2.0.1.so":    "be648633bd76467c5ca0b2644f435db6f44e6da5bb8f57afbcb859d9b665f73b",
	"libtcl9tkimgtga2.0.1.so":    "d678d8b57374fc067797b076f9ba43d2759888e25aa35a5a728050ad71090c04",
	"libtcl9tkimgtiff2.0.1.so":   "0d29284dffa11526d418ddd89810f9ee14858add15ae2afc63d098aa9182b7d7",
	"libtcl9tkimgwindow2.0.1.so": "fd730fdd2a410aac43c518b870ac285750f76e000eb63f2b2eb63df1905b4752",
	"libtcl9tkimgxbm2.0.1.so":    "714b819cfe9416e969355bd7adfe95d74090d294f1851096b043e435b60dbb26",
	"libtcl9tkimgxpm2.0.1.so":    "68665600fdc5aa63f04b0aaa7b900aefeb904b93edb158ccadf3dbf0227cdcad",
	"libtcl9zlibtcl1.3.1.so":     "8db12f4efc463e0c96bdafc11263ab3f22b3615eab1415497872f4d66224be1a",
	"libtk9.0.3.zip":             "ade670393bd3361792b9b8a5494c507aa89739fe32136bc280e8e16278bdc0a0",
}
