// Copyright 2024 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !tk.purego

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

//go:embed embed/linux/amd64/lib.zip
var libZip []byte

//go:embed embed/linux/amd64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.so":               "75d7a6f3d5ec74f1fd1b6f4d527f3fd567036d285f4a3df27f8153e306577296",
	"libtcl9jpegtcl9.6.0.so":     "51da32c271290842647de1aa9e6f31afe382786fa34b8d56cfb729012b84e22f",
	"libtcl9pngtcl1.6.44.so":     "280c739ba27464579bffbeedbb45f5a6d3ddd0fad71009a1cd9e302683a5a484",
	"libtcl9tifftcl4.7.0.so":     "a55556fdc43b0f8b14d2c3efd9e30b85f9220480bf5dfae2feab6c25b05f0f20",
	"libtcl9tk9.0.so":            "d496a78bfd3b8d8f4be33bc224459cf3a666303099d6b11a8b9d8d4765a6071e",
	"libtcl9tkimg2.0.1.so":       "3a8b02c90955fc727ce394653c5d1c60f700cdf73cf1a8e7f6d2fc7009c4cdae",
	"libtcl9tkimgbmp2.0.1.so":    "e5918363711775c7ec0accc9c78d0cca0da910f1aa7d75a5a5567c473b15a3b7",
	"libtcl9tkimgdted2.0.1.so":   "21bd9d73320b5800249733558ecd6a13452df582ed8e1056e85cd6c2db40e6b9",
	"libtcl9tkimgflir2.0.1.so":   "69ae2cc056f73b27c9f0f5f36bc252474666771cc41c529d6a8a4a6e1c1892c2",
	"libtcl9tkimggif2.0.1.so":    "88fdf18ade0e5300c5562db4f1ed0a803c10d085e9db324120ecb74d29d68666",
	"libtcl9tkimgico2.0.1.so":    "8effabfc76af4924077c9f7296fbd43dff431895eb40a0512986217757f547d5",
	"libtcl9tkimgjpeg2.0.1.so":   "21258ac5137852267424422e3e82e288fa720bad9e0aac61b2fea5a3c2329b45",
	"libtcl9tkimgpcx2.0.1.so":    "77aafb2077b8cff02d996b73b2bea9a3c82e958696131af8862b6b88d2b75481",
	"libtcl9tkimgpixmap2.0.1.so": "eee573b774c00770ad499b00914927723266cd1f748dc3f56222c9dbb18f9686",
	"libtcl9tkimgpng2.0.1.so":    "2d38db9860c92ab19369410245fe0319eee125ed44d4dcd413469de315197910",
	"libtcl9tkimgppm2.0.1.so":    "c69ad7f8bfc4f436ccdff79c7215bacc253f1ad2fa32336139a94e9304aab814",
	"libtcl9tkimgps2.0.1.so":     "720bd91c519058f5507489d101c94b6af21e59c8dddec61dc0d1a7bb3a81cc59",
	"libtcl9tkimgraw2.0.1.so":    "15abd524f2d19e4b83165907d9c97a269fefd97a8d49c5c2bcbce8be4c65bb80",
	"libtcl9tkimgsgi2.0.1.so":    "59177dd88070d558b7045bee8eb4e982aa56090d4e5c2e7882545637488a23f1",
	"libtcl9tkimgsun2.0.1.so":    "56b8fdd456a85500a475df1b4c71f657f780aade536a480211ffbe997ee5fa04",
	"libtcl9tkimgtga2.0.1.so":    "eb19dc3129063ac078fb573a91af997bd6be138a8976051bee55fdff0e9b447f",
	"libtcl9tkimgtiff2.0.1.so":   "05ae15501159adb70d73cc5be0f02f65c1879e7c2e0e38e942cf2a95a481158d",
	"libtcl9tkimgwindow2.0.1.so": "77a65acf02c7e4a67c0ca8a80cf322486e9d60baac9aac5c859a4b0ea363284e",
	"libtcl9tkimgxbm2.0.1.so":    "36e5ddb7b1c5ffda5674b43773a4e77af7c9f2e0cb58963910982e2c761b066c",
	"libtcl9tkimgxpm2.0.1.so":    "7e8c0a8524b485d5c3a71a8a4f8c8e2ebcb05705261b41857070cb38b076ef09",
	"libtcl9zlibtcl1.3.1.so":     "91906139477ad31dfae7dd07d574395717e4918e73b08c9ed3ba225d6d6311a2",
	"libtk9.0.3.zip":             "a9addddcf1b8347217d5c40c88141ab753913e68c44ddd9b4c2389a4db9ab323",
}
