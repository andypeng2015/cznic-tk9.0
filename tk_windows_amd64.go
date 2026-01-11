// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import _ "embed"

const (
	tclBin = "tcl90.dll"
	tkBin  = "tcl9tk90.dll"
)

var moreDLLs = []*dllInfo{
	{"tcl9tkimg201.dll", "Tkimg_Init"},
	{"tcl9jpegtcl960.dll", "Jpegtcl_Init"},
	{"tcl9tkimgjpeg201.dll", "Tkimgjpeg_Init"},
	{"tcl9tkimgbmp201.dll", "Tkimgbmp_Init"},
	{"tcl9tkimgico201.dll", "Tkimgico_Init"},
	{"tcl9tkimgpcx201.dll", "Tkimgpcx_Init"},
	{"tcl9tkimgxpm201.dll", "Tkimgxpm_Init"},
	{"tcl9zlibtcl131.dll", "Zlibtcl_Init"},
	{"tcl9pngtcl1644.dll", "Pngtcl_Init"},
	{"tcl9tkimgpng201.dll", "Tkimgpng_Init"},
	{"tcl9tkimgppm201.dll", "Tkimgppm_Init"},
	{"tcl9tkimgtga201.dll", "Tkimgtga_Init"},
	{"tcl9tifftcl470.dll", "Tifftcl_Init"},
	{"tcl9tkimgtiff201.dll", "Tkimgtiff_Init"},
	{"tcl9tkimgxbm201.dll", "Tkimgxbm_Init"},
}

//go:embed embed/windows/amd64/lib.zip
var libZip []byte

//go:embed embed/windows/amd64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtk9.0.3.zip":         "78c17157869d328fcd07b28cc90d39c2a9abde0e92aaadbf312fa5b478b6c692",
	"libtommath.dll":         "2d760fefb452665b6af8c8d9d29f3a8378f10fc0847cdd9938ea0cb5edf1d573",
	"tcl90.dll":              "65fff6be62f221c77ea33d6f6f7eeec8d345df4556248fe851917ec99062c8d0",
	"tcl9dde14.dll":          "ba62fb6a60105cff7d489f540552c82b6fba0b8c0a55b681e563ccdec64be966",
	"tcl9jpegtcl960.dll":     "173ef4b8ff86320eecba7df34cbd51cb9f04ce09f21599ab4be6d90c0eb268d5",
	"tcl9pngtcl1644.dll":     "f6bb774bd8e7e0d1ac60b025bce25b98ead3d100a17562efa33a912deaa3533a",
	"tcl9registry13.dll":     "d420c150295fe57622405c1d72d8591b53df35e1e0a8430ab0547e1f594a0268",
	"tcl9tifftcl470.dll":     "bdfb28c1fdd4a8504ba241f28c91184f3b3a46ea4ed72c73c19326bdbc67ff97",
	"tcl9tk90.dll":           "78591864abdc5b573473e7a644cf8df0726be8ca03c4a1ad5ce6b016493c0768",
	"tcl9tkimg201.dll":       "7086296697968f0956723e4d80a1a698df4d0da7e61bfae5a2bccdc1c8af6914",
	"tcl9tkimgbmp201.dll":    "567c3023bd2b60180e7d93fc2cf166be3a8a810c5caa0be3e88bf94268b80af8",
	"tcl9tkimgdted201.dll":   "36341e91996d4e9ded4ded2d44501d1f991a41e8b89de0b284413dab7b4997d7",
	"tcl9tkimgflir201.dll":   "365b320855c698c9bc8f6c16b89a112581151d2bf9885be971730fe39bb2ab74",
	"tcl9tkimggif201.dll":    "afdc7344716b118b01e5cc83c031c773d6716506c6e14436e0f948bbd86985ce",
	"tcl9tkimgico201.dll":    "2f6198a17b55ffd123593b2530158955de9408b48121a72e98e2bb03b39c6cd3",
	"tcl9tkimgjpeg201.dll":   "0ed3223f0ff0357bb581e3213fd060f7941e543f281e4108e85cac58032ab94f",
	"tcl9tkimgpcx201.dll":    "8fe433a1114fabbede118db796eda4727d9dbfabd99a5001bc0fb79fe5257079",
	"tcl9tkimgpixmap201.dll": "1ecb7a135b4b97aa00753b09b862ffaef5b3c784bca2949e71f05f89ca7e3485",
	"tcl9tkimgpng201.dll":    "b8ab04e5d20731cfe1ff150fd419fd3ab69f140fd324cbec29707e9bceb19e16",
	"tcl9tkimgppm201.dll":    "bcd1dfc8ea4a5d17e1e6b7649c77b8ccba56e808f70f409c07c1b05706f3df1c",
	"tcl9tkimgps201.dll":     "5f97bf2976adc25cc1ec1124d73caa44be2fc320dc76b20cffecf173d5f56518",
	"tcl9tkimgraw201.dll":    "ba7e3c289652fc64fd1525e1bf894451b8f7f76a9c53a0a59a8e82c808127fba",
	"tcl9tkimgsgi201.dll":    "50537b42e8ef24d652d60c1ec24f4c50a42da93fec74d66ef085e0812e61e8a7",
	"tcl9tkimgsun201.dll":    "5999cd82f231a6fb6bc9ad617279eab346beddefe1a89081b39d03289bfb5e11",
	"tcl9tkimgtga201.dll":    "747aafc1f988cebe161a483a5cb15a0007d339dbd86a78e702be467381d4b89d",
	"tcl9tkimgtiff201.dll":   "4717a5e70f89f03afbaf4955b3f5bceb4edaf8b3ddb46a2c86f98ea1ca0c9717",
	"tcl9tkimgwindow201.dll": "d8e6240a5b24e674834a2e5209d04b6159aee51e5dcff4e955b1815f2aacffe6",
	"tcl9tkimgxbm201.dll":    "6a7f266c6123a7bfcc262539d172b57926bedfce734a23c8370a430cf69bb819",
	"tcl9tkimgxpm201.dll":    "90f902751c55209105fa665367e187e7466827f964a968f20ef693a7d8ee910f",
	"tcl9zlibtcl131.dll":     "0f303fdd4aa3b1d61239a4fb3e8ad158bafa2a8692b51710d0151e5aec08a333",
	"tcldde14.dll":           "462ac107b49c2f47978610a0b8a342475430c44d63f53b5255541fe166de9cf3",
	"tclregistry13.dll":      "0897ee16a949d60782972da5b93b406b6ff8bf16caf45b86da918abe980e2481",
	"zlib1.dll":              "04117778e255ed158cf6a4a1e51aa40f49124d9035208218fbfebbe565cf254d",
}
