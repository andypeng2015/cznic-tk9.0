// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "libtcl9.0.dylib"
	tkBin  = "libtcl9tk9.0.dylib"
)

var moreDLLs = []*dllInfo{
	{"libtcl9tkimg2.0.1.dylib", "Tkimg_Init"},
	{"libtcl9jpegtcl9.6.0.dylib", "Jpegtcl_Init"},
	{"libtcl9tkimgjpeg2.0.1.dylib", "Tkimgjpeg_Init"},
	{"libtcl9tkimgbmp2.0.1.dylib", "Tkimgbmp_Init"},
	{"libtcl9tkimgico2.0.1.dylib", "Tkimgico_Init"},
	{"libtcl9tkimgpcx2.0.1.dylib", "Tkimgpcx_Init"},
	{"libtcl9tkimgxpm2.0.1.dylib", "Tkimgxpm_Init"},
	{"libtcl9zlibtcl1.3.1.dylib", "Zlibtcl_Init"},
	{"libtcl9pngtcl1.6.44.dylib", "Pngtcl_Init"},
	{"libtcl9tkimgpng2.0.1.dylib", "Tkimgpng_Init"},
	{"libtcl9tkimgppm2.0.1.dylib", "Tkimgppm_Init"},
	{"libtcl9tkimgtga2.0.1.dylib", "Tkimgtga_Init"},
	{"libtcl9tifftcl4.7.0.dylib", "Tifftcl_Init"},
	{"libtcl9tkimgtiff2.0.1.dylib", "Tkimgtiff_Init"},
	{"libtcl9tkimgxbm2.0.1.dylib", "Tkimgxbm_Init"},
}

//go:embed embed/darwin/arm64/lib.zip
var libZip []byte

//go:embed embed/darwin/arm64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.dylib":               "b637954718aaf3df9dba12c3f4185504065f73958532cd40a80867743ad3fe82",
	"libtcl9jpegtcl9.6.0.dylib":     "fa7794329810f32a26c27c86c29497b38524221ad8eaad86872b3642c1e4f80f",
	"libtcl9pngtcl1.6.44.dylib":     "ae23bc55390e60a1f317aed66a2f0d9e8995a8e0567861fc41b2973db77c0878",
	"libtcl9tifftcl4.7.0.dylib":     "d9243867767c1937337104b60502f70f8b85bb6559be40223604bd149c137b33",
	"libtcl9tk9.0.dylib":            "9bceef052a9d36ff2e3c7a18de5c677d9b7c739aecd665a6e1981f8a6e45b03e",
	"libtcl9tkimg2.0.1.dylib":       "19697453ca74201542fb3a7bde56f16e432f263383926b88af44048854747448",
	"libtcl9tkimgbmp2.0.1.dylib":    "35c2c00c3536c4f1bb6e998c18a2186d67959c9d8d74c07d098cb4e3fdd580a1",
	"libtcl9tkimgdted2.0.1.dylib":   "024904c85c8b852536325cc04c3ed3a13936064633ceb0ded56dcf98550f291e",
	"libtcl9tkimgflir2.0.1.dylib":   "5d52702d5bc3bd3d18afc5935c7dca5d45c3cc2e3003cc1826c719173cdc0b17",
	"libtcl9tkimggif2.0.1.dylib":    "9c5029d1c1b982a4fe5383759e71c4d50c8544848ce35976b6d73d9b48c8e501",
	"libtcl9tkimgico2.0.1.dylib":    "41720c8662ef2d625bcc982fa3d3bed3dcf7cbe8e07ba05eb9bc5fa63c3c9e5d",
	"libtcl9tkimgjpeg2.0.1.dylib":   "6c0694c79f22711685820631815390751088b6c1f02b47d3465d54cb6bd25959",
	"libtcl9tkimgpcx2.0.1.dylib":    "9889cd703ce54db4f0ea7428bdbe6170d662b9a3011b949b8d1a0591bac68d25",
	"libtcl9tkimgpixmap2.0.1.dylib": "743260f9f50c6c1cc0610beaae8303325b81147ef79e7df82e8584a0accb78cd",
	"libtcl9tkimgpng2.0.1.dylib":    "bf750ba4cf0f6fbde2d3739a6956c05a238c07e19e136abbccbc4dea174d9cec",
	"libtcl9tkimgppm2.0.1.dylib":    "149808542580e10217fd68d2ca8cb02fe765e7e91ad05a290929c83846ed3fc4",
	"libtcl9tkimgps2.0.1.dylib":     "659290f9c3fe5c8ca55cad8638f580305628c337bc2dd6552ecaaad63d5589ad",
	"libtcl9tkimgraw2.0.1.dylib":    "48119c149ca5999bb963b599585495ecfe060110c07371b491ec5e31c8ddfcdb",
	"libtcl9tkimgsgi2.0.1.dylib":    "e5c781d73830b2ab1f61737573a36a73de09edcb7d796f3e5629524aea5aa7e8",
	"libtcl9tkimgsun2.0.1.dylib":    "0d7da4413de187656f75ebfdaebe0d1351f4fb9a5d52dc885179df6f9fb82d18",
	"libtcl9tkimgtga2.0.1.dylib":    "aaeb8d4a5f8f7b84a6fe92bfbf43eaec49ee64a3b400ebc1d61a38e0b38fd2ec",
	"libtcl9tkimgtiff2.0.1.dylib":   "4f668f0a23f188eebec6afb5d067e7c8208b7c4f3d9b0dfc1509969f62e8d118",
	"libtcl9tkimgwindow2.0.1.dylib": "874d30c287621f3e234d94f41702bd0b804f4b763f7a9c25f8bb6a3ab7aa2c1c",
	"libtcl9tkimgxbm2.0.1.dylib":    "1079f831f73da6ca4b98207358fb92a5693725b466b4de19a5b585599b5056c1",
	"libtcl9tkimgxpm2.0.1.dylib":    "5b9c980b2dfdc70d376373fd2078bd76b3027e03a4b38c1797af8ffe67e2c220",
	"libtcl9zlibtcl1.3.1.dylib":     "6009cffa01f334382304a113cd34fad332d1ff44cd2e035fa1ec4aa57b707005",
	"libtk9.0.3.zip":                "43943d20fc21684f12d2543ff050ebea31ae8967a9ba397cc7f1de6842909acd",
}
