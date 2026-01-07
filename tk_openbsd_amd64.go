// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "libtcl90.so.1.0"
	tkBin  = "libtcl9tk90.so.1.0"
)

var moreDLLs = []*dllInfo{
	{"libtcl9tkimg201.so", "Tkimg_Init"},
	{"libtcl9jpegtcl960.so", "Jpegtcl_Init"},
	{"libtcl9tkimgjpeg201.so", "Tkimgjpeg_Init"},
	{"libtcl9tkimgbmp201.so", "Tkimgbmp_Init"},
	{"libtcl9tkimgico201.so", "Tkimgico_Init"},
	{"libtcl9tkimgpcx201.so", "Tkimgpcx_Init"},
	{"libtcl9tkimgxpm201.so", "Tkimgxpm_Init"},
	{"libtcl9zlibtcl131.so", "Zlibtcl_Init"},
	{"libtcl9pngtcl1644.so", "Pngtcl_Init"},
	{"libtcl9tkimgpng201.so", "Tkimgpng_Init"},
	{"libtcl9tkimgppm201.so", "Tkimgppm_Init"},
	{"libtcl9tkimgtga201.so", "Tkimgtga_Init"},
	{"libtcl9tifftcl470.so", "Tifftcl_Init"},
	{"libtcl9tkimgtiff201.so", "Tkimgtiff_Init"},
	{"libtcl9tkimgxbm201.so", "Tkimgxbm_Init"},
}

//go:embed embed/openbsd/amd64/lib.zip
var libZip []byte

//go:embed embed/openbsd/amd64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl90.so.1.0":          "8e1352514afa8945c3fc8afb86f4b0c2c21c8154d1aadc62099068b067f8de90",
	"libtcl9jpegtcl960.so":     "0b0e1b5772f03f4bdd156ccdba8c27d432559971e8ac0c54fb3fc4e410e3ef86",
	"libtcl9pngtcl1644.so":     "b3dadd6154e978266458378ef17a16af94dde4d53bfb838cead11be66414ad25",
	"libtcl9tifftcl470.so":     "f27cbeec35fb1cbbc0e807a7e6e82a54301157c0e138116c3a00f0c4de95dc1b",
	"libtcl9tk90.so.1.0":       "443cfebd8203cbfed12b979c6bfe26f1988c7764e8bb2ac11df5b064e01a9dab",
	"libtcl9tkimg201.so":       "ea4a14a7e636fd302d8bd07af99fea24ff2e2345ec22a9619302e142c8dc6695",
	"libtcl9tkimgbmp201.so":    "17f5a4f0801c8489d200e1058dc711dc099082c28b9b809bef998f1e8826559a",
	"libtcl9tkimgdted201.so":   "b28dc20af765b859bc14540c0fc74982d7736834e5ce325593aabb25dea52640",
	"libtcl9tkimgflir201.so":   "16dd291f4458a8138637be1264a22299d315ef7fb05e18e3147244030448f595",
	"libtcl9tkimggif201.so":    "cbd0a6e0a4373220bd3e32cbd7e19f3455794a9d66d02f8b54b755c9f7769583",
	"libtcl9tkimgico201.so":    "0cce2dc2828575951f7e05bd0f86de47fe9f38a78e1f254216a767d37292bdc1",
	"libtcl9tkimgjpeg201.so":   "47bd7bef924d4c560d81f52a20b88f7e91b7eb70dbbccd1690a67841afd045b6",
	"libtcl9tkimgpcx201.so":    "16cdeb8153e8e9f592b652776c64bc89f77bf58bf2baf3174fc57d1a7462de29",
	"libtcl9tkimgpixmap201.so": "819f5d02247ccb3f799199fe30e355aa5950c818527b1d4013af41e9bcc8b2d3",
	"libtcl9tkimgpng201.so":    "a7a33d3f10dfa7355e855731f767a8cf75c956f47cefebff85ad667677ade10d",
	"libtcl9tkimgppm201.so":    "d3a798152c50a91e06edbb9c747b5656703db234e85b3d8b747cb244a9a575a6",
	"libtcl9tkimgps201.so":     "fe8948500204abaad6581ae296c9a46c3ff9f3039fc12072d646d4e93f4024c4",
	"libtcl9tkimgraw201.so":    "e62b4a860df0f7e47ec603a601d884c5dfec77f44bf0a2880424d64e4a2f1aa3",
	"libtcl9tkimgsgi201.so":    "ec2a821077d4f5a0a67282bdeb8a7aa975a180db741c4784e5b81fba232c7878",
	"libtcl9tkimgsun201.so":    "eb4f697c7dfac3c75cfb2533834376370b159cc8d3aa7524a40b30200c1ccdc3",
	"libtcl9tkimgtga201.so":    "9da8b770d9777ad31b1c53ea89f446c87811f04bebcf8d34235d3b7180888a4d",
	"libtcl9tkimgtiff201.so":   "b6c6cf72b49dd9f7059be48aec2ba474e618ab2852ef805e46a348bfb92eff3a",
	"libtcl9tkimgwindow201.so": "6a241a6450cda9728477b151784ea86df925549aebfb2081ddcf8dd84117256a",
	"libtcl9tkimgxbm201.so":    "6910669db328e6f15f5ddaef727af7a332feecd49c30ea371f3db2fc01b195bf",
	"libtcl9tkimgxpm201.so":    "eb9bd69411d8243cb41dd3968f7e181b6c990c61e163a72a82f71da2ff3cdedf",
	"libtcl9zlibtcl131.so":     "92554c13afe926614f342080a101013340b2c84a8d555bfa145be91698678b24",
	"libtk9.0.3.zip":           "5c8e71e292d64acef3d8267c5984b63f41297482d4a4874c04608bb0b5565c5d",
}
