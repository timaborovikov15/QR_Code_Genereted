package main

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"net/http"

	"github.com/skip2/go-qrcode"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		text := r.URL.Query().Get("text")
		var qrBase64 string

		if text != "" {
			qr, err := qrcode.New(text, qrcode.High)
			if err == nil {
				qrImg := qr.Image(512)
				bounds := qrImg.Bounds()
				resultImg := image.NewRGBA(bounds)
				draw.Draw(resultImg, bounds, qrImg, image.Point{}, draw.Src)

				logoSize := 96
				innerSize := 76
				center := logoSize / 2
				outerRadius := float64(logoSize / 2)

				logoImg := image.NewRGBA(image.Rect(0, 0, logoSize, logoSize))
				whiteColor := color.RGBA{R: 255, G: 255, B: 255, A: 255}

				hasher := md5.New()
				_, _ = hasher.Write([]byte(text))
				hash := hasher.Sum(nil)

				rColor := uint8(hash[0]%180 + 50)
				gColor := uint8(hash[1]%180 + 50)
				bColor := uint8(hash[2]%180 + 50)
				uniqueColor := color.RGBA{R: rColor, G: gColor, B: bColor, A: 255}

				for x := 0; x < logoSize; x++ {
					for y := 0; y < logoSize; y++ {
						dx := float64(x - center)
						dy := float64(y - center)
						dist := math.Sqrt(dx*dx + dy*dy)

						if dist <= outerRadius {
							logoImg.Set(x, y, whiteColor)
						}
					}
				}

				gridSize := 6
				cellSize := innerSize / gridSize
				startX := (logoSize - innerSize) / 2
				startY := (logoSize - innerSize) / 2

				for i := 0; i < gridSize/2; i++ {
					for j := 0; j < gridSize; j++ {
						hashByte := hash[(i*gridSize+j)%len(hash)]
						if hashByte%2 == 0 {
							fillCell(logoImg, startX+i*cellSize, startY+j*cellSize, cellSize, uniqueColor, center)
							fillCell(logoImg, startX+(gridSize-1-i)*cellSize, startY+j*cellSize, cellSize, uniqueColor, center)
						}
					}
				}

				offset := image.Pt((bounds.Dx()-logoSize)/2, (bounds.Dy()-logoSize)/2)
				draw.Draw(resultImg, logoImg.Bounds().Add(offset), logoImg, image.Point{}, draw.Over)

				var buf bytes.Buffer
				if err := png.Encode(&buf, resultImg); err == nil {
					qrBase64 = base64.StdEncoding.EncodeToString(buf.Bytes())
				}
			}
		}

		htmlStart := `
			<!DOCTYPE html>
			<html lang="ru">
			<head>
				<meta charset="UTF-8">
				<meta name="viewport" content="width=device-width, initial-scale=1.0">
				<title>Generative QR Generator</title>
				<style>
					* { box-sizing: border-box; margin: 0; padding: 0; font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; }
					body { background: linear-gradient(135deg, #111827 0%, #312e81 100%); min-height: 100vh; display: flex; justify-content: center; align-items: center; padding: 20px; }
					.card { background: rgba(255, 255, 255, 0.95); padding: 40px; border-radius: 24px; box-shadow: 0 20px 40px rgba(0,0,0,0.4); width: 100%; max-width: 480px; text-align: center; }
					h2 { color: #1e1b4b; margin-bottom: 10px; font-size: 26px; font-weight: 800; }
					p { color: #4b5563; font-size: 14px; margin-bottom: 30px; }
					.form-group { display: flex; flex-direction: column; gap: 15px; margin-bottom: 25px; }
					input[type="text"] { width: 100%; padding: 14px 20px; border: 2px solid #e5e7eb; border-radius: 14px; font-size: 16px; outline: none; transition: all 0.3s; }
					input[type="text"]:focus { border-color: #4f46e5; box-shadow: 0 0 0 4px rgba(79, 70, 229, 0.15); }
					button { background: linear-gradient(to right, #4f46e5, #7c3aed); color: white; border: none; padding: 14px; border-radius: 14px; font-size: 16px; font-weight: bold; cursor: pointer; box-shadow: 0 4px 15px rgba(79, 70, 229, 0.4); transition: transform 0.2s, opacity 0.2s; }
					button:hover { opacity: 0.95; transform: translateY(-1px); }
					.qr-result { margin-top: 25px; padding-top: 25px; border-top: 2px solid #f3f4f6; display: flex; flex-direction: column; align-items: center; gap: 20px; }
					.qr-image { width: 250px; height: 250px; border-radius: 20px; box-shadow: 0 10px 30px rgba(0,0,0,0.15); padding: 14px; background: #fff; }
					.download-btn { background: #1f2937; color: white; text-decoration: none; padding: 12px 25px; border-radius: 12px; font-size: 14px; font-weight: 600; display: inline-flex; align-items: center; gap: 8px; transition: background 0.2s; }
					.download-btn:hover { background: #111827; }
				</style>
			</head>
			<body>
				<div class="card">
					<h2>Generative QR Art </h2>
					<p>Математически уникальный узор и цвет для каждой ссылки</p>
					<form action="/" method="GET" class="form-group">`

		htmlForm := `<input type="text" name="text" value="` + text + `" placeholder="Введите текст или URL для магии..." required autocomplete="off">
						<button type="submit">Сгенерировать арт-код</button>
					</form>`

		htmlResult := ""
		if qrBase64 != "" {
			htmlResult = `
				<div class="qr-result">
					<img class="qr-image" src="data:image/png;base64,` + qrBase64 + `" alt="QR Code">
					<a href="data:image/png;base64,` + qrBase64 + `" download="qrcode.png" class="download-btn">
						Сохранить уникальный PNG
					</a>
				</div>`
		}

		htmlEnd := `
				</div>
			</body>
			</html>`

		_, _ = fmt.Fprint(w, htmlStart+htmlForm+htmlResult+htmlEnd)
	})

	fmt.Println("Генератор запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}

func fillCell(img *image.RGBA, startX, startY, size int, c color.RGBA, center int) {
	radius := float64(size*3 - 2)
	for x := startX; x < startX+size; x++ {
		for y := startY; y < startY+size; y++ {
			dx := float64(x - center)
			dy := float64(y - center)
			if math.Sqrt(dx*dx+dy*dy) <= radius {
				img.Set(x, y, c)
			}
		}
	}
}
