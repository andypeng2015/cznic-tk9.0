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

// Keep last for internal/shasig.go to update.
var shasig = map[string]string{
	"libtcl9.0.so":               "33895420467e3706bc12e7778da71c320e55fb6c2582ad89afe47ecd236f579c",
	"libtcl9jpegtcl9.6.0.so":     "c9baf43fb1256134a2022d1cf29aa5cc00014c5267039d7ee9f18bcfed342762",
	"libtcl9pngtcl1.6.44.so":     "ba9fa3883a9aa4a25e579ae4a04942d56d8a229c37b55cbc2f7f52d2ae89288e",
	"libtcl9tifftcl4.7.0.so":     "b34f33f904743ba514be8751a16678db00652b35c5e9b0c278c2af51c1b6b2bc",
	"libtcl9tk9.0.so":            "abfad2bde229e31dff826fa193e6f5630e8a6b2c4df78540df16b0951dbb5f79",
	"libtcl9tkimg2.0.1.so":       "ac6958363212309e4a340a6eaa344b6abdb6862f997c3ef543b727c4bef1b6bb",
	"libtcl9tkimgbmp2.0.1.so":    "c148948ef53f04300703a9a95fea457526e172496e214bc44848f8068ad8b4b4",
	"libtcl9tkimgdted2.0.1.so":   "85fc5601fa16f554808165d4b19f947e143eb80f4071a033c19eaa7ab774aa01",
	"libtcl9tkimgflir2.0.1.so":   "567947391491a1e21fccf390129a336a1d4367c291ab04938048350a4c0b4f62",
	"libtcl9tkimggif2.0.1.so":    "6151e0369a5c148f41a29d20bc3e0e2e467371a3d494785d3f48abe532cbf715",
	"libtcl9tkimgico2.0.1.so":    "de0b61e3fa9c0c643ff3bfd91b1e48fca34b8ce34c437b7f7ea61beaed54b887",
	"libtcl9tkimgjpeg2.0.1.so":   "3a2910b5c4467f9ca2dae13682677ce65704e2f48c2c559cd51e7ec248b3e8c9",
	"libtcl9tkimgpcx2.0.1.so":    "e67496425532ad99950fb9136a681593b851941f1c3ac9be10736ffb678cdefa",
	"libtcl9tkimgpixmap2.0.1.so": "f8bfda738c7f8d9b93cd45d5a7a1b46576bf3db1c5784e6be5f1ca6dc6a1b39c",
	"libtcl9tkimgpng2.0.1.so":    "1d797a6b04c4a07b1cf4b6425820f5f0348a026435ae0b47686b7efa8f8f89a8",
	"libtcl9tkimgppm2.0.1.so":    "9f9d679764ca21a6fafad83d811bf711bb9fcfbe154293e34721872b44432824",
	"libtcl9tkimgps2.0.1.so":     "dff1789901c10bd7685635aa76bddd388e463a9e958a4946c352a613744d2588",
	"libtcl9tkimgraw2.0.1.so":    "7663c93165a7ec78eed483377085c8189812b011e9721baafffa106bbd92a15c",
	"libtcl9tkimgsgi2.0.1.so":    "d3dca18735bafc20de19d9c6ff9b4dc27773c4c7b81dd6f922de201b129b3267",
	"libtcl9tkimgsun2.0.1.so":    "037a11f07746be42e1b0916b890bdffd497083e21a25d3621909405d1876ff39",
	"libtcl9tkimgtga2.0.1.so":    "0c3b5e1d52174323c450dd8d94efe18965774e1f6fad947dc30da78fc6dea365",
	"libtcl9tkimgtiff2.0.1.so":   "e9e7754b241106d3ac6df3410cb9c1f1f4807a3ed040cfa3d43cf254fcfdf2d1",
	"libtcl9tkimgwindow2.0.1.so": "a9fe30a333f033f5aaefc9f37be4bf8caa82e5fda8a10e8278c9731f914afbcf",
	"libtcl9tkimgxbm2.0.1.so":    "9857f9b4b7272f5077c1d4d866e31b505058955f8c6916ff8986da1b642d1482",
	"libtcl9tkimgxpm2.0.1.so":    "b8086e9d21ddccd036afc07ccea10cc9c85635f53b8eac8f211c51e5bd67462d",
	"libtcl9zlibtcl1.3.1.so":     "fdeec7815328ef5cf01824538f7384e92ff9edd0a149358395e6be634e8ab83a",
	"libtk9.0.1.zip":             "8c8fc8fdd4f86baafb85fcd2b46a635b61e942739aeed0981d3200eca3526621",
}
