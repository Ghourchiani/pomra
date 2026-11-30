package capability

import (
	"fmt"
	"strings"

	"github.com/BTF-Kabir-2020/pomra/internal/i18n"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

// DoctorReport is a zero-dependency health/intelligence view of what is usable.
type DoctorReport struct {
	OK              bool     `json:"ok"`
	MandatoryInfra  string   `json:"mandatory_infra"` // always "none"
	CoreReady       []string `json:"core_ready"`
	OptionalReady   []string `json:"optional_ready"`
	OptionalDormant []string `json:"optional_dormant"`
	Planned         []string `json:"planned"`
	Advice          []string `json:"advice"`
}

func Doctor(lang string) DoctorReport {
	r := DoctorReport{
		OK:             true,
		MandatoryInfra: "none — Kafka/Redis/SQL/GraphQL/PayPal/Binance never required",
	}
	for _, c := range All() {
		switch c.Level {
		case Core:
			r.CoreReady = append(r.CoreReady, c.ID)
		case Optional:
			r.OptionalDormant = append(r.OptionalDormant, c.ID)
		case Planned:
			r.Planned = append(r.Planned, c.ID)
		}
	}
	for _, a := range witness.Catalog() {
		if a.Status == "complete" || a.Status == "example" {
			r.OptionalReady = append(r.OptionalReady, "adapter:"+a.Name)
		}
	}
	r.Advice = i18n.DoctorAdvice(lang)
	return r
}

func (r DoctorReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Pomra doctor\n")
	fmt.Fprintf(&b, "mandatory_infra: %s\n", r.MandatoryInfra)
	fmt.Fprintf(&b, "core (%d): %s\n", len(r.CoreReady), strings.Join(r.CoreReady, ", "))
	fmt.Fprintf(&b, "adapters ready to enable: %s\n", strings.Join(r.OptionalReady, ", "))
	fmt.Fprintf(&b, "optional capabilities (dormant until configured): %d\n", len(r.OptionalDormant))
	fmt.Fprintf(&b, "planned: %d\n", len(r.Planned))
	for _, a := range r.Advice {
		fmt.Fprintf(&b, "• %s\n", a)
	}
	return b.String()
}
