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

//go:embed embed/linux/amd64/lib.zip
var libZip []byte

//go:embed embed/linux/amd64/tcl_library.zip
var libTcl []byte

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.so":               "78a142ebeee77aaf69f432975bd7a5ab6bac46b1c292f0fcaa5609848c6fb589",
	"libtcl9jpegtcl9.6.0.so":     "81c4f297194a056e787279fa44dd8fe8ca236d7868e98c27cdd030aba73d87aa",
	"libtcl9pngtcl1.6.44.so":     "3e66fe55ec8f5e8813ba8f69a3a6fb56067a27cdba17ed5cb95fbe703709ff1e",
	"libtcl9tifftcl4.7.0.so":     "7b6f6816ee56f8b6bd67618739cb3d780b2c2be418fb64b7a1b1f7e977493d7d",
	"libtcl9tk9.0.so":            "1d49d57035716cd9896c927aa5570901471799b9b4ad67e84af1be99696c1394",
	"libtcl9tkimg2.0.1.so":       "3f643be26ba3dbc1ffc45f09f2f966c60527257d4fdcbe00219cc0ac1e8b3e80",
	"libtcl9tkimgbmp2.0.1.so":    "a20fbf736d711a092561f6f78b8ccbcafd7bf5f83652599cec3e441c714129db",
	"libtcl9tkimgdted2.0.1.so":   "65e4ae765a1b831f7a63d7f3e75fb6a73d890131c3d93a76a2433a34e28a0a66",
	"libtcl9tkimgflir2.0.1.so":   "28813b033d8876e5490cd7c448f0665239c2e4ab00c7a3ead4a526c02cbfeee0",
	"libtcl9tkimggif2.0.1.so":    "c58775a9871d1c49c01a9603754e9a5a803307b8968c2462623f12f18ad5c5aa",
	"libtcl9tkimgico2.0.1.so":    "ce0c1b9ef11223417248f44ec1a2a783819a0087d77f368084480da72dbf1ac7",
	"libtcl9tkimgjpeg2.0.1.so":   "c3a3620544cbb4a0ab9a186ddf76f23196c31c3573601255ff5fff29e8133e94",
	"libtcl9tkimgpcx2.0.1.so":    "98a252c4d28573b00104be359375060b403fc3847b1c3720ff899f68a937071a",
	"libtcl9tkimgpixmap2.0.1.so": "6a8d6573e2455fc36c845f8b11871b9e87de3bd301d0f4a9bdc3ea98300bfd04",
	"libtcl9tkimgpng2.0.1.so":    "8b90a6749c1843c1ae14b91beb987dc8f8bb1672e7a89d018009b485f42461c8",
	"libtcl9tkimgppm2.0.1.so":    "173c85aebc7b86a806a1d7eaa123f0bb17761bb06b9c82ec22089be400f155d7",
	"libtcl9tkimgps2.0.1.so":     "1f76b84962f847ae81b1542da1f2f7bcf951dfda9ad9c1d6629b1bab2b209836",
	"libtcl9tkimgraw2.0.1.so":    "ae73de3b11baf52cf52b74e8e98250ba22752f4bc893c1e1158f094e0d70c5ba",
	"libtcl9tkimgsgi2.0.1.so":    "d699f1df6b39ca740638cdfebddb870c02be92d4dcac124d5b49d004540f09e1",
	"libtcl9tkimgsun2.0.1.so":    "c183573b682823b819ce3907e4f2b57a1f26a68e9f721828d76b163009e01f9d",
	"libtcl9tkimgtga2.0.1.so":    "68ae5ecca5e1d3279198a9b3b6dd3daa0478c254b49cd474201a21e33beb7b6a",
	"libtcl9tkimgtiff2.0.1.so":   "b075597aeae6b7aaf55f4eac29ebc49022915fe06abf7ef7f8702d08660bfea0",
	"libtcl9tkimgwindow2.0.1.so": "7d0f0a8545b6bc2a42f4a1eacb720f79f93dde8e94abc119ac43a7ea297215cb",
	"libtcl9tkimgxbm2.0.1.so":    "df61a3ba065537d8bbfc1403ab19715e53e8657b8e8ad01a337c2bddda63370e",
	"libtcl9tkimgxpm2.0.1.so":    "0d832e88e36442febd48e50c3bd5bc0c1b00215e09a79009052f289a87e7b8a5",
	"libtcl9zlibtcl1.3.1.so":     "53f0ef2fc8de439498e747d5081a542b28caeb83a2e9e0b2bc6054ada3457f8d",
	"libtk9.0.3.zip":             "923f3aa094ad19b202c0232a552d51c5f8cbf00185fe7002001932f5af9fc44f",
}
