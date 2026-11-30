package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/score"
)

// Format is optional. Default remains JSON on stdout.
type Format string

const (
	FormatJSON  Format = "json"
	FormatSARIF Format = "sarif"
	FormatHTML  Format = "html"
)

func Render(r report.Report, format string) ([]byte, error) {
	switch Format(strings.ToLower(strings.TrimSpace(format))) {
	case "", FormatJSON:
		return r.JSON()
	case FormatSARIF:
		return toSARIF(r)
	case FormatHTML:
		return toHTML(r)
	default:
		return nil, fmt.Errorf("unknown format %q (json|sarif|html)", format)
	}
}

func toSARIF(r report.Report) ([]byte, error) {
	type msg struct {
		Text string `json:"text"`
	}
	type result struct {
		RuleID  string `json:"ruleId"`
		Level   string `json:"level"`
		Message msg    `json:"message"`
	}
	type run struct {
		Tool struct {
			Driver struct {
				Name    string `json:"name"`
				Version string `json:"version"`
				Rules   []struct {
					ID               string `json:"id"`
					ShortDescription msg    `json:"shortDescription"`
				} `json:"rules"`
			} `json:"driver"`
		} `json:"tool"`
		Results []result `json:"results"`
	}
	out := map[string]any{
		"version": "2.1.0",
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
	}
	var run0 run
	run0.Tool.Driver.Name = "pomra"
	run0.Tool.Driver.Version = "0.1.0"
	run0.Tool.Driver.Rules = []struct {
		ID               string `json:"id"`
		ShortDescription msg    `json:"shortDescription"`
	}{
		{ID: "payment-security-scenario", ShortDescription: msg{Text: "Payment webhook security scenario"}},
	}
	for _, res := range r.Results {
		level := "note"
		switch res.Overall.Code {
		case "FAIL":
			level = "error"
		case "INCONCLUSIVE":
			level = "warning"
		case "PASS":
			level = "none"
		}
		run0.Results = append(run0.Results, result{
			RuleID:  "payment-security-scenario",
			Level:   level,
			Message: msg{Text: fmt.Sprintf("%s: %s", res.Assertion.Scenario, res.Overall.Message)},
		})
	}
	out["runs"] = []run{run0}
	return json.MarshalIndent(out, "", "  ")
}

// Shareable HTML — designed to screenshot / drop in Discord / LinkedIn.
func toHTML(r report.Report) ([]byte, error) {
	sc := score.FromReport(r)
	var b bytes.Buffer
	b.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Pomra Score `)
	fmt.Fprintf(&b, "%d</title>", sc.Score)
	b.WriteString(`<style>
:root{--bg:#0b0f0e;--ink:#e8f0ec;--mute:#8aa396;--pass:#3dd68c;--fail:#ff5c5c;--inc:#e6b84d;--line:#1c2a24}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);
font-family:"IBM Plex Mono","ui-monospace",Menlo,Consolas,monospace;min-height:100vh}
.wrap{max-width:880px;margin:0 auto;padding:3rem 1.25rem 4rem}
.brand{font-size:.75rem;letter-spacing:.22em;text-transform:uppercase;color:var(--mute)}
.score{font-size:clamp(4rem,16vw,7rem);font-weight:700;line-height:1;margin:.4rem 0}
.grade{font-size:1.25rem;color:var(--mute)}
.bar{height:10px;background:var(--line);margin:1.25rem 0 1.75rem;overflow:hidden}
.bar>i{display:block;height:100%;background:linear-gradient(90deg,#1f6f54,var(--pass))}
.hl{font-size:1.05rem;max-width:36ch;line-height:1.45;margin:0 0 2rem}
table{width:100%;border-collapse:collapse;font-size:.92rem}
th,td{padding:.7rem .4rem;border-bottom:1px solid var(--line);text-align:left}
th{color:var(--mute);font-weight:500;font-size:.72rem;letter-spacing:.08em;text-transform:uppercase}
.pass{color:var(--pass)}.fail{color:var(--fail)}.inc{color:var(--inc)}
.share{margin-top:2rem;padding:1rem;border:1px solid var(--line);color:var(--mute);font-size:.85rem}
footer{margin-top:2.5rem;color:var(--mute);font-size:.75rem}
</style></head><body><div class="wrap">`)
	b.WriteString(`<div class="brand">Pomra · Payment webhook truth score</div>`)
	fmt.Fprintf(&b, `<div class="score">%d</div><div class="grade">Grade %s · %s</div>`, sc.Score, html.EscapeString(sc.Grade), html.EscapeString(string(r.Overall.Code)))
	fmt.Fprintf(&b, `<div class="bar"><i style="width:%d%%"></i></div>`, sc.Score)
	fmt.Fprintf(&b, `<p class="hl">%s</p>`, html.EscapeString(sc.Headline))
	b.WriteString(`<table><thead><tr><th>Scenario</th><th>Verdict</th><th>Detail</th></tr></thead><tbody>`)
	for _, res := range r.Results {
		fmt.Fprintf(&b, `<tr><td>%s</td><td class="%s">%s</td><td>%s</td></tr>`,
			html.EscapeString(res.Assertion.Scenario),
			classFor(string(res.Overall.Code)),
			html.EscapeString(string(res.Overall.Code)),
			html.EscapeString(res.Overall.Message))
	}
	b.WriteString(`</tbody></table>`)
	fmt.Fprintf(&b, `<div class="share">Share: %s</div>`, html.EscapeString(sc.Share))
	fmt.Fprintf(&b, `<footer>Generated %s · JSON is canonical · missing evidence ≠ PASS</footer>`, html.EscapeString(r.CreatedAt.Format(time.RFC3339)))
	b.WriteString(`</div></body></html>`)
	return b.Bytes(), nil
}

func classFor(code string) string {
	switch code {
	case "FAIL":
		return "fail"
	case "PASS":
		return "pass"
	default:
		return "inc"
	}
}
