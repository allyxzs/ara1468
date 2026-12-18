package main

import "fmt"

func graficoSVG() string {
	d := demo()
	rows := ""
	for i, q := range d.Queue {
		y := 70 + i*64
		w := q.Minutes * 18
		rows += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#eef4ff\" font-family=\"sans-serif\" font-size=\"18\">%s %s</text><rect x=\"360\" y=\"%d\" width=\"%d\" height=\"30\" rx=\"15\" fill=\"#a3e635\"/><text x=\"%d\" y=\"%d\" fill=\"#a3e635\" font-family=\"sans-serif\" font-size=\"16\">%d min</text>",
			y+21, q.BestTime, q.Target, y, w, 372+w, y+21, q.Minutes)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 440\"><rect width=\"900\" height=\"440\" rx=\"28\" fill=\"#0a1022\"/><text x=\"30\" y=\"42\" fill=\"#fff\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"700\">Backyard Astronomy Club — demo queue</text>%s</svg>\n", rows)
}
