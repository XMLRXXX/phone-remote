package main

import "github.com/skip2/go-qrcode"

// qrMatrix 用纯 Go 算出二维码的黑白格子。
// 原来网页里靠 qrcode.js 画 canvas，现在直接把矩阵交给 GDI 一个一个方块画。
func qrMatrix(text string) ([][]bool, bool) {
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return nil, false
	}
	q.DisableBorder = true
	return q.Bitmap(), true
}