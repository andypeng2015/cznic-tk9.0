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

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtk9.0.3.zip":         "6bf4a574497e271dec882d8194df9c5f79661210211a1304a56955a6df910031",
	"libtommath.dll":         "2d760fefb452665b6af8c8d9d29f3a8378f10fc0847cdd9938ea0cb5edf1d573",
	"tcl90.dll":              "5905f36c716079c1d1080fa864c11f1f755360d679039acf5be35358eee7e37d",
	"tcl9dde14.dll":          "be71170c7bc11ee2bdf3abf2832a9ee8e63d046140a7363212182747fada0e25",
	"tcl9jpegtcl960.dll":     "8e6e48c1eb93a7e72a30a7a30041dadef1de196182a70e7a756a69a3d1f5b5be",
	"tcl9pngtcl1644.dll":     "331c568f7056b23f2ffd5eb6311e5fb6edc975c1e4e31314d4c9fe8d9f5d61f1",
	"tcl9registry13.dll":     "3cbc5835e0fe0affaacf283b9f0902653a05d006da5fa96e94caf1c97dee7c7c",
	"tcl9tifftcl470.dll":     "593577402553ea293bcb12e58246324e4273c1297e0af5094d1d532628b0c4c1",
	"tcl9tk90.dll":           "68be62206d45b7e45d5028f5a580a366ddd9d8b019f83a290997fd9a46255cda",
	"tcl9tkimg201.dll":       "e4032fe4d4042e8a7fff50c803a8ac2481043f6dcf0d46c6bb60b542a783f1bc",
	"tcl9tkimgbmp201.dll":    "3651c8b85d8296eca06ff4fb9dc465558feff404e23872e4c6081a05d5bfb215",
	"tcl9tkimgdted201.dll":   "149ced8fbf826479d284b71c2a76b7a94f63e3b158e43666a7406aff0490e711",
	"tcl9tkimgflir201.dll":   "a6c4756006ae7c08299c31ca7b155248017af22f82f7f52525b6c253fd1fb161",
	"tcl9tkimggif201.dll":    "26a4d3bd35b595b34488e4e0ba0252094dd7cb3c28eb166965738ef06c10db9c",
	"tcl9tkimgico201.dll":    "44743e90676fb844fe22e1ca73402d0b74c72f45ba0e3fd0fc5edf76a50cbe3e",
	"tcl9tkimgjpeg201.dll":   "6466b7120f2c990fd3e08923f50cb07930e771a9e40ed07fc443b7d3ec3757a3",
	"tcl9tkimgpcx201.dll":    "50a402e85587099ad18ff83f0a15d1646ee8efc3974875d6e01b27f7220e19ea",
	"tcl9tkimgpixmap201.dll": "6e0b5a9dddb30cb2399d270b9814c98629f79e955fc61b63798b67573ddefbb0",
	"tcl9tkimgpng201.dll":    "b6a8154d18b509f5c3a3aa3910be7f205ba51129bed506d3e80af616edb1249c",
	"tcl9tkimgppm201.dll":    "d75c8f4f656f86112b3d9bf5949be4726683ad04011259e65abaa99c18576899",
	"tcl9tkimgps201.dll":     "0587e5926026ec6bb19b97dda3b0974765cda4321d57833f16d969f7dd349d16",
	"tcl9tkimgraw201.dll":    "c60803f6e3874c4c33a539ba846bcc204383c05fddb32c6afce4fd73b97cdb51",
	"tcl9tkimgsgi201.dll":    "e16fe948394c64d45ff24555dfdd97cf17bc9299404f1aa08a9cd2013e917e2c",
	"tcl9tkimgsun201.dll":    "9168879c59b48195cd789ff50d24dd12066d24697597d63235fd4dcc6ae1c7de",
	"tcl9tkimgtga201.dll":    "001469ad6789edefaf869d22c9f7f56b9b46963443c38a767a2da568dec11faf",
	"tcl9tkimgtiff201.dll":   "d49d4aec686b9686b1093713045522ae631915afaa318e432d91879b63666f86",
	"tcl9tkimgwindow201.dll": "c6f70300a1c448f3ac7427fc457a8ecc6b5134dc44f0f5e0968835ed80f402a8",
	"tcl9tkimgxbm201.dll":    "a4bab8f90a9ef1ac01edeb07a46f1c0cb4931c3b7865a7fe897fa7832717b473",
	"tcl9tkimgxpm201.dll":    "ab66680734582dd676271d3fa71aa0ad70118899426bb28254f76e7f3501eca1",
	"tcl9zlibtcl131.dll":     "6ec2d733a4a282cc53b754fc6e895bb8ae0b03fc2b765ea8f18ba7c5049caec2",
	"tcldde14.dll":           "1045139106ad8afdb887413578313c6b53c46a1c4b33716a8c612189d2149a01",
	"tclregistry13.dll":      "50796f03512204804dce6af3684ab9b5fbc681e982bae3ae240129a4b8cd6e3c",
	"zlib1.dll":              "04117778e255ed158cf6a4a1e51aa40f49124d9035208218fbfebbe565cf254d",
}
